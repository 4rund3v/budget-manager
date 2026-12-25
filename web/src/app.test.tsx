import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { ApiError, type EntryInput, shouldRetry, type Category } from "./api";
import { divisions, inOrder } from "./categories";
import { EntryForm, type EntryFormProps } from "./EntryForm";
import { formatRupees, nextDate, shiftMonth, today } from "./format";

const answers: Record<string, unknown> = {
  "/api/accounts": [
    { id: 1, name: "Bank", type: "bank", balance: 0, statementDay: null, dueDay: null, archived: false },
    { id: 2, name: "Card", type: "credit_card", balance: -500, statementDay: 15, dueDay: 5, archived: false },
  ],
  "/api/categories": [
    { id: 10, name: "Food", kind: "expense", isLoan: false, archived: false },
    { id: 13, parentId: 10, name: "Bakery", kind: "expense", isLoan: false, archived: false },
    { id: 11, name: "Salary", kind: "income", isLoan: false, isSalary: true, archived: false },
    { id: 12, name: "Lent", kind: "expense", isLoan: true, archived: false },
  ],
  "/api/loans": [],
  "/api/savings": {
    goals: [],
    investments: [{ id: 40, goalId: 1, name: "PPF", platform: "SBI", openedOn: "2026-01-01", openingInvested: 0, openingValue: 0, expectedReturn: 7, paysInterest: true, archived: false, invested: 0, value: 0, valuedOn: "2026-01-01", shares: [] }],
  },
  "/api/people": [{ id: 20, name: "Ravi", openingBalance: 0, balance: 0 }],
  "/api/events": [
    { id: 30, name: "Old trip", startsOn: "2020-01-01", endsOn: "2020-01-05", income: 0, expense: 0 },
    { id: 31, name: "Long trip", startsOn: "2020-01-01", endsOn: "2999-01-05", income: 0, expense: 0 },
  ],
};
const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), { status });
let sent: { method: string; url: string; body: EntryInput }[];
let failures: number;

beforeEach(() => {
  sent = [];
  failures = 0;
  localStorage.clear();
  vi.stubGlobal("fetch", (url: string, init: RequestInit) => {
    if (init.method === "GET") return Promise.resolve(json(answers[url]));
    sent.push({ method: init.method ?? "", url, body: JSON.parse(init.body as string) as EntryInput });
    return failures-- > 0 ? Promise.reject(new TypeError("offline")) : Promise.resolve(json({ id: 1 }, 201));
  });
});
afterEach(cleanup);

function show(props: Partial<EntryFormProps> = {}) {
  const onClose = vi.fn();
  const client = new QueryClient({ defaultOptions: { mutations: { retry: shouldRetry, retryDelay: 1 } } });
  render(<QueryClientProvider client={client}><EntryForm onClose={onClose} {...props} /></QueryClientProvider>);
  return onClose;
}

async function choose(label: RegExp, option: string) {
  await userEvent.click(await screen.findByRole("combobox", { name: label }));
  await userEvent.click(await screen.findByRole("option", { name: option }));
}

test("a lost connection retries with the same key", async () => {
  failures = 1;
  const onClose = show();
  await userEvent.type(screen.getByLabelText(/Amount/), "99.50");
  await choose(/Category/, "Food");
  await choose(/Account/, "Card");
  await userEvent.click(screen.getByRole("button", { name: "Save" }));
  await waitFor(() => expect(onClose).toHaveBeenCalledOnce());
  expect(sent).toHaveLength(2);
  expect(sent[0]?.body).toEqual(sent[1]?.body);
  expect(sent[0]?.body).toMatchObject({ kind: "expense", amount: "99.50", accountId: 2, categoryId: 10, paymentMethod: "card" });
});

test("paying a card bill is a transfer with the amount filled in", async () => {
  const onClose = show({ preset: { kind: "transfer", toAccountId: 2, amount: 500 } });
  await choose(/From/, "Bank");
  await userEvent.click(screen.getByRole("button", { name: "Save" }));
  await waitFor(() => expect(onClose).toHaveBeenCalledOnce());
  expect(sent[0]?.body).toMatchObject({ kind: "transfer", amount: "500", accountId: 1, toAccountId: 2, categoryId: 0 });
});

test("editing keeps the month and updates the same entry", async () => {
  show({ entry: { id: 7, kind: "expense", amount: 20, accountId: 1, categoryId: 10, paymentMethod: "upi", date: "2026-12-29", month: "2027-01", note: "" } });
  await screen.findByText("Food");
  await screen.findByText("Bank");
  await userEvent.click(screen.getByRole("button", { name: "Save" }));
  await waitFor(() => expect(sent).toHaveLength(1));
  expect(sent[0]).toMatchObject({ method: "PUT", url: "/api/entries/7", body: { month: "2027-01" } });
});

test("lending asks who it is with, and other spending does not", async () => {
  show();
  await userEvent.type(screen.getByLabelText(/Amount/), "500");
  await choose(/Account/, "Bank");
  await choose(/Category/, "Food");
  expect(screen.queryByRole("combobox", { name: /Person/ })).toBeNull();
  await choose(/Category/, "Lent");
  await choose(/Person/, "Ravi");
  await userEvent.click(screen.getByRole("button", { name: "Save" }));
  await waitFor(() => expect(sent).toHaveLength(1));
  expect(sent[0]?.body).toMatchObject({ categoryId: 12, personId: 20, eventId: 0 });
});

test("the last event stays chosen only until it ends", async () => {
  localStorage.setItem("last-event", "31");
  show();
  expect(await screen.findByText("Long trip")).toBeTruthy();
  cleanup();
  localStorage.setItem("last-event", "30");
  show();
  await screen.findByRole("combobox", { name: /Event/ });
  await waitFor(() => expect(screen.queryByText("Long trip")).toBeNull());
  expect(screen.queryByText("Old trip")).toBeNull();
});

test("saving moves money from an account to an investment", async () => {
  show({ preset: { kind: "saving" } });
  await userEvent.type(screen.getByLabelText(/Amount/), "12500");
  await choose(/Investment/, "PPF");
  await choose(/From/, "Bank");
  expect(screen.queryByRole("combobox", { name: /Category/ })).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Save" }));
  await waitFor(() => expect(sent).toHaveLength(1));
  expect(sent[0]?.body).toMatchObject({ kind: "saving", amount: "12500", accountId: 1, investmentId: 40, categoryId: 0 });
});

test("answers from the server are not retried", () => {
  expect(shouldRetry(0, new ApiError(400, "bad"))).toBe(false);
  expect(shouldRetry(0, new TypeError("offline"))).toBe(true);
  expect(shouldRetry(3, new TypeError("offline"))).toBe(false);
});

test("dates and money are formatted for India", () => {
  expect(today(new Date(2027, 0, 5, 0, 30))).toBe("2027-01-05");
  expect(shiftMonth("2026-12", 1)).toBe("2027-01");
  expect(shiftMonth("2027-01", -1)).toBe("2026-12");
  expect(formatRupees(150000)).toBe("₹1,50,000");
});

test("the next date follows the start day and the interval", () => {
  expect(nextDate("2026-11-10", 1, "2026-12-24")).toBe("2027-01-10");
  expect(nextDate("2026-11-10", 12, "2026-12-24")).toBe("2027-11-10");
  expect(nextDate("2026-12-31", 1, "2027-02-01")).toBe("2027-02-28");
  expect(nextDate("2027-03-05", 12, "2026-12-24")).toBe("2027-03-05");
});

test("category parts follow their group", () => {
  const list = (answers["/api/categories"] as Category[]).toReversed();
  expect(inOrder(list).map((c) => c.name)).toEqual(["Lent", "Salary", "Food", "Bakery"]);
  const general = { categoryId: 10, within: [] };
  expect(divisions({ categoryId: 10, within: [general] })).toEqual([]);
  expect(divisions({ categoryId: 10, within: [general, { categoryId: 13, within: [] }] })).toHaveLength(2);
});

test("the month is filled in from the date and kind", async () => {
  show({ preset: { kind: "expense", date: "2026-12-29", amount: 10 } });
  expect(screen.getByLabelText(/Counts towards/)).toHaveProperty("value", "2026-12");
  await userEvent.click(screen.getByRole("button", { name: "Saving" }));
  expect(screen.getByLabelText(/Counts towards/)).toHaveProperty("value", "2027-01");
  await userEvent.click(screen.getByRole("button", { name: "Income" }));
  expect(screen.getByLabelText(/Counts towards/)).toHaveProperty("value", "2026-12");
  await choose(/Category/, "Salary");
  expect(screen.getByLabelText(/Counts towards/)).toHaveProperty("value", "2027-01");
});
