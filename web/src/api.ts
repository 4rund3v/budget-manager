import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

export type EntryKind = "expense" | "income" | "transfer" | "cashback" | "adjustment" | "saving" | "withdrawal";
export type AccountType = "bank" | "credit_card" | "wallet" | "cash";
export type PaymentMethod = "upi" | "card" | "cash" | "other";

export interface Account {
  id: number;
  name: string;
  type: AccountType;
  balance: number;
  statementDay: number | null;
  dueDay: number | null;
  archived: boolean;
}

export interface Category {
  id: number;
  /** The category that this one is part of. */
  parentId?: number;
  name: string;
  kind: "income" | "expense";
  isLoan: boolean;
  isSalary?: boolean;
  archived: boolean;
  /** The app looks it up by name, so it cannot be renamed. */
  nameIsFixed?: boolean;
}

export interface Entry {
  id: number;
  kind: EntryKind;
  amount: number;
  accountId: number;
  toAccountId?: number;
  categoryId?: number;
  paymentMethod: PaymentMethod;
  date: string;
  month: string;
  note: string;
  personId?: number;
  eventId?: number;
  investmentId?: number;
  loanId?: number;
}

/** Amounts are sent as text so that the server alone decides how to round. */
export interface EntryInput extends Omit<Entry, "id" | "amount"> {
  amount: string;
  clientKey: string;
}

export interface MonthTotals {
  month: string;
  income: number;
  expense: number;
  saved: number;
  net: number;
}

export interface CategoryTotal {
  categoryId: number;
  name: string;
  amount: number;
  /** How the amount divides, if the category has parts. */
  within: CategoryTotal[];
}

export interface Person {
  id: number;
  name: string;
  openingBalance: number;
  /** Positive when they owe you, negative when you owe them. */
  balance: number;
}

export interface Event {
  id: number;
  name: string;
  startsOn: string;
  endsOn?: string;
  income: number;
  expense: number;
}

export interface Reminder {
  accountId: number;
  name: string;
  dueOn: string;
  amount: number;
  overdue: boolean;
}

export interface Report {
  totals: MonthTotals;
  categories: CategoryTotal[];
  trend: MonthTotals[];
}

export interface RecurringRule {
  id: number;
  name: string;
  kind: "income" | "expense" | "saving";
  accountId: number;
  categoryId?: number;
  investmentId?: number;
  loanId?: number;
  everyMonths: number;
  startsOn: string;
  endsOn?: string;
  autoPost: boolean;
  amounts: { from: string; amount: number }[];
}

/** The usual way to pay from each type of account. */
export const methods: Record<AccountType, PaymentMethod> = { bank: "upi", credit_card: "card", cash: "cash", wallet: "other" };

export interface Goal {
  id: number;
  /** Whose goal it is. Missing means the user's own. */
  personId?: number;
  name: string;
  targetAmount: number;
  targetDate?: string;
  frequency: "" | "monthly" | "yearly";
  targets: { startsOn: string; once: boolean; amount: number }[];
  /** Planned and saved are for the period that starts here. */
  periodStart: string;
  planned: number;
  saved: number;
  invested: number;
  value: number;
}

export interface GoalOutlook {
  goalId: number;
  name: string;
  frequency: Goal["frequency"];
  targetAmount: number;
  targetDate?: string;
  value: number;
  /** What each open investment is expected to bring. The return is a yearly percentage. */
  parts: { investmentId: number; name: string; expectedReturn: number; value: number; monthly: number; expected: number; growth: number }[];
  /** The last one is the current period. */
  periods: { startsOn: string; endsOn: string; planned: number; saved: number; open: boolean }[];
  /** The shortfall over finished periods. Negative means ahead. */
  behind: number;
  /** Ways to get back on plan: one payment now, or an extra amount for some months. Zeros unless behind. */
  makeUp: { now: number; monthly: number; months: number; /** What the goal loses by its target date otherwise. */ cost: number };
  /** Average saving a month, or the plan's if no month has finished. */
  pace: number;
  paceIsPlan: boolean;
  needed: number;
  expected: number;
  short: number;
  history: { date: string; amount: number }[];
  path: { date: string; needed: number; expected: number }[];
  /** What it would be worth by always following the plan. Empty without a plan. */
  plan: { date: string; amount: number }[];
}

export interface CategoryChange extends CategoryTotal {
  within: CategoryChange[];
  previous: number;
  average: number;
}

export interface MonthSpending extends MonthTotals {
  fixed: number;
  variable: number;
}

export interface SpendingInsights {
  unfinished: boolean;
  categories: CategoryChange[];
  months: MonthSpending[];
}

export interface YearReport extends Omit<MonthTotals, "month"> {
  categories: CategoryTotal[];
  months: MonthTotals[];
}

export interface Investment {
  id: number;
  goalId: number;
  name: string;
  platform: string;
  openedOn: string;
  openingInvested: number;
  openingValue: number;
  /** A yearly percentage. */
  expectedReturn: number;
  /** Interest is added to the balance, as with PPF. */
  paysInterest: boolean;
  archived: boolean;
  invested: number;
  value: number;
  valuedOn: string;
  /** What other people put in. */
  shares: { personId: number; amount: number }[];
}

export interface Growth {
  date: string;
  value: number;
  added: number;
  gain: number;
}

export interface History {
  growth: Growth[];
  contributions: { id: number; date: string; amount: number; personId?: number; note: string; opening: boolean; interest: boolean }[];
}

export interface Loan {
  id: number;
  name: string;
  lender: string;
  rate: number;
  payment: number;
  everyMonths: number;
  firstPaymentOn: string;
  borrowed: number;
  interestPaid: number;
  principal: number;
  owed: number;
  interestLeft: number;
  neverEnds: boolean;
  plan: { date: string; payment: number; interest: number; owed: number }[];
}

export interface Worth {
  accounts: number;
  investments: number;
  people: number;
  cards: number;
  loans: number;
  total: number;
  /** In other people's goals, so not part of the total. */
  others: number;
}

export interface PendingItem {
  ruleId: number;
  name: string;
  dueOn: string;
  expected: number;
}

/** The server answered with an error. Anything else thrown by a request is a connection problem. */
export class ApiError extends Error {
  readonly status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

export async function request<T = undefined>(method: string, path: string, body?: unknown): Promise<T> {
  const response = await fetch(`/api${path}`, {
    method,
    headers: { "Content-Type": "application/json" },
    ...(body === undefined ? {} : { body: JSON.stringify(body) }),
  });
  if (!response.ok) {
    const detail = (await response.json().catch(() => ({}))) as { error?: string };
    throw new ApiError(response.status, detail.error ?? "something went wrong");
  }
  return (response.status === 204 ? undefined : await response.json()) as T;
}

/** Retries connection problems only. An answer from the server will not change. */
export const shouldRetry = (failures: number, error: Error) => !(error instanceof ApiError) && failures < 3;

export const errorText = (error: Error) =>
  error instanceof ApiError ? error.message : "Could not reach the server. Check your connection.";

const useGet = <T>(path: string) => useQuery({ queryKey: [path], queryFn: () => request<T>("GET", path) });

export const useAccounts = () => useGet<Account[]>("/accounts");
export const useCategories = () => useGet<Category[]>("/categories");
export const useReport = (month: string) => useGet<Report>(`/report?month=${month}`);
export const useYearReport = (year: number) => useGet<YearReport>(`/report/year?year=${year}`);
export const useGoalInsights = () => useGet<GoalOutlook[]>("/insights/goals");
export const useSpendingInsights = (month: string) => useGet<SpendingInsights>(`/insights/spending?month=${month}`);
export const useRecurring = () => useGet<RecurringRule[]>("/recurring");
export const usePending = () => useGet<PendingItem[]>("/recurring/pending");
export const usePeople = () => useGet<Person[]>("/people");
export const useEvents = () => useGet<Event[]>("/events");
export const useEventSpending = (id: string) => useGet<CategoryTotal[]>(`/events/${id}/spending`);
export const useSavings = () => useGet<{ goals: Goal[]; investments: Investment[] }>("/savings");
export const useHistory = (id: string) => useGet<History>(`/investments/${id}/history`);
export const useLoans = () => useGet<Loan[]>("/loans");
export const useWorth = () => useGet<Worth>("/worth");
export const useReminders = () => useGet<Reminder[]>("/reminders");
/** The filter is a query string, such as "month=2027-01&category=5" or "person=3". */
export const useEntries = (filter: string) => useGet<Entry[]>(`/entries?${filter}`);

export interface Change {
  method: "POST" | "PUT" | "DELETE";
  path: string;
  body?: unknown;
}

/** Sends a change, then refreshes everything on screen, since one entry affects many totals. */
export function useChange(onDone?: () => void) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ method, path, body }: Change) => request<unknown>(method, path, body),
    onSuccess: () => {
      void client.invalidateQueries();
      onDone?.();
    },
  });
}
