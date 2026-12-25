import {
  Alert, Button, Dialog, DialogActions, DialogContent, DialogTitle, MenuItem, Stack, TextField,
  ToggleButton, ToggleButtonGroup, useMediaQuery, useTheme,
} from "@mui/material";
import { useState } from "react";
import {
  type Account, type Entry, type EntryInput, type EntryKind,
  errorText, methods, useAccounts, useCategories, useChange, useEvents, useLoans, usePeople, useSavings,
} from "./api";
import { inOrder, mainCategories } from "./categories";
import { MonthInput, SelectInput } from "./fields";
import { NameField } from "./NameField";
import { monthFor, today } from "./format";

const kinds: [EntryKind, string][] = [
  ["expense", "Expense"], ["income", "Income"], ["transfer", "Transfer"], ["saving", "Saving"], ["cashback", "Cashback"], ["withdrawal", "Withdrawal"], ["adjustment", "Adjust"],
];

const remembered = (key: string) => localStorage.getItem(`last-${key}`) ?? "";

export interface EntryFormProps {
  /** An entry to edit. */
  entry?: Entry;
  /** Starting values for a new entry. */
  preset?: Partial<Entry>;
  onClose: () => void;
}

export function EntryForm({ entry, preset, onClose }: EntryFormProps) {
  const start = entry ?? preset ?? {};
  const [kind, setKind] = useState<EntryKind>(start.kind ?? "expense");
  const [amount, setAmount] = useState(start.amount ? String(Math.abs(start.amount)) : "");
  const [takeAway, setTakeAway] = useState((start.amount ?? 0) < 0);
  const [accountId, setAccountId] = useState(start.accountId ? String(start.accountId) : remembered("account"));
  const [toAccountId, setToAccountId] = useState(String(start.toAccountId ?? ""));
  const [categoryId, setCategoryId] = useState(String(start.categoryId ?? (entry ? "" : remembered("category"))));
  const [date, setDate] = useState(start.date ?? today());
  const [month, setMonth] = useState(start.month ?? "");
  const [note, setNote] = useState(start.note ?? "");
  const [personId, setPersonId] = useState(String(start.personId ?? ""));
  const [eventId, setEventId] = useState(String(start.eventId ?? (entry ? "" : remembered("event"))));
  const [investmentId, setInvestmentId] = useState(String(start.investmentId ?? ""));
  const [loanId, setLoanId] = useState(String(start.loanId ?? ""));
  // One key per form, so pressing Save again after a lost connection cannot add a second entry.
  const [clientKey] = useState(() => crypto.randomUUID());

  const accounts = (useAccounts().data ?? []).filter((a) => !a.archived || a.id === start.accountId);
  const hasCategory = kind === "expense" || kind === "income" || kind === "cashback";
  const categoryKind = kind === "income" ? "income" : "expense";
  const categories = inOrder((useCategories().data ?? []).filter((c) => c.kind === categoryKind && !c.archived));
  const people = usePeople().data ?? [];
  const events = useEvents().data ?? [];
  const investments = (useSavings().data?.investments ?? []).filter((i) => !i.archived || i.id === start.investmentId);
  const loans = useLoans().data ?? [];
  const change = useChange(onClose);
  const theme = useTheme();
  const fullScreen = useMediaQuery(theme.breakpoints.down("sm"));

  // A remembered choice may no longer be valid for this kind, so only offer real options.
  const known = (id: string, list: { id: number }[]) => (list.some((item) => String(item.id) === id) ? id : "");
  const account = known(accountId, accounts);
  const toAccount = known(toAccountId, accounts);
  const category = known(categoryId, categories);
  const isLoan = kind !== "cashback" && categories.some((c) => String(c.id) === category && c.isLoan);
  const person = known(personId, people);
  const isInvestment = kind === "saving" || kind === "withdrawal";
  const investment = known(investmentId, investments);
  const loan = known(loanId, loans);
  const repaysLoan = kind === "expense" && loans.length > 0 && (loan !== "" || categories.some((c) => String(c.id) === category && c.name === "Loan repayment"));
  // During a trip the last event stays chosen. After it ends, it no longer is.
  const usable = events.filter((e) => entry !== undefined || preset?.eventId === e.id || eventId !== remembered("event") || !e.endsOn || e.endsOn >= today());
  const event = known(eventId, usable);

  const usualMonth = monthFor(date, kind === "saving" || (kind === "income" && categories.some((c) => String(c.id) === category && c.isSalary === true)));

  const save = () => {
    const type = accounts.find((a) => String(a.id) === account)?.type ?? "bank";
    const input: EntryInput = {
      kind,
      amount: kind === "adjustment" && takeAway ? `-${amount}` : amount,
      accountId: Number(account),
      toAccountId: kind === "transfer" ? Number(toAccount) : 0,
      categoryId: hasCategory ? Number(category) : 0,
      paymentMethod: entry && entry.accountId === Number(account) ? entry.paymentMethod : methods[type],
      date,
      month,
      note,
      clientKey,
      personId: isLoan ? Number(person) : 0,
      eventId: Number(event),
      investmentId: isInvestment ? Number(investment) : 0,
      loanId: repaysLoan ? Number(loan) : 0,
    };
    if (!entry) {
      localStorage.setItem("last-account", account);
      localStorage.setItem("last-event", event);
      if (kind === "expense") localStorage.setItem("last-category", category);
    }
    change.mutate({ method: entry ? "PUT" : "POST", path: entry ? `/entries/${entry.id}` : "/entries", body: input });
  };

  const accountField = (label: string, value: string, set: (id: string) => void, except?: string) => (
    <TextField select required label={label} value={value} onChange={(e) => set(e.target.value)}>
      {accounts.filter((a: Account) => String(a.id) !== except).map((a) => (
        <MenuItem key={a.id} value={String(a.id)}>{a.name}</MenuItem>
      ))}
    </TextField>
  );

  return (
    <Dialog open fullWidth maxWidth="xs" fullScreen={fullScreen} onClose={onClose}>
      <form onSubmit={(e) => { e.preventDefault(); save(); }}>
        <DialogTitle>{entry ? "Edit entry" : "Add entry"}</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ pt: 1 }}>
            <ToggleButtonGroup exclusive size="small" color="primary" value={kind} aria-label="Kind of entry"
              onChange={(_, next: EntryKind | null) => { if (next) setKind(next); }}
              sx={{ display: "grid", gridTemplateColumns: "repeat(4, 1fr)", gap: 1, "& .MuiToggleButton-root": { border: 1, borderColor: "divider", borderRadius: "8px !important", m: 0 } }}>
              {kinds.map(([value, label]) => <ToggleButton key={value} value={value}>{label}</ToggleButton>)}
            </ToggleButtonGroup>
            <TextField required autoFocus label="Amount (₹)" value={amount} onChange={(e) => setAmount(e.target.value)}
              slotProps={{ htmlInput: { inputMode: "decimal", autoComplete: "off" } }} />
            {kind === "adjustment" && (
              <TextField select label="Change" value={takeAway ? "less" : "more"} onChange={(e) => setTakeAway(e.target.value === "less")}>
                <MenuItem value="more">Add to the balance</MenuItem>
                <MenuItem value="less">Take from the balance</MenuItem>
              </TextField>
            )}
            {hasCategory && (
              <NameField label="Category" noun="category" path="/categories" extra={{ kind: categoryKind }}
                required={kind !== "cashback"} value={category} onChange={setCategoryId} options={categories} groups={mainCategories(categories)} />
            )}
            {repaysLoan && (
              <SelectInput label="Loan" value={loan} onChange={setLoanId} options={[["", "None"], ...loans.map((l): [string, string] => [String(l.id), l.name])]} />
            )}
            {isInvestment && (
              <SelectInput required label="Investment" value={investment} onChange={setInvestmentId} options={investments.map((i) => [String(i.id), i.name])}
                help={investments.length === 0 ? "Add one on the Investments page first." : undefined} />
            )}
            {isLoan && (
              <NameField label="Person" noun="person" path="/people" required value={person} onChange={setPersonId} options={people} />
            )}
            {accountField(kind === "transfer" || kind === "saving" ? "From" : "Account", account, setAccountId)}
            {kind === "transfer" && accountField("To", toAccount, setToAccountId, account)}
            <TextField required type="date" label="Date" value={date} slotProps={{ inputLabel: { shrink: true } }}
              onChange={(e) => { setDate(e.target.value); setMonth(""); }} />
            <NameField label="Event" noun="event" path="/events" extra={{ startsOn: date }} value={event} onChange={setEventId} options={events} />
            <TextField label="Note" value={note} onChange={(e) => setNote(e.target.value)} slotProps={{ htmlInput: { maxLength: 500 } }} />
            <MonthInput label="Counts towards" value={month || usualMonth} onChange={setMonth}
              help={usualMonth === date.slice(0, 7) ? undefined : "From the 25th, salary and savings count for the next month."} />
            {change.error && <Alert severity="error">{errorText(change.error)}</Alert>}
          </Stack>
        </DialogContent>
        <DialogActions>
          {entry && (
            <Button color="error" sx={{ mr: "auto" }} disabled={change.isPending}
              onClick={() => { if (confirm("Delete this entry?")) change.mutate({ method: "DELETE", path: `/entries/${entry.id}` }); }}>
              Delete
            </Button>
          )}
          <Button onClick={onClose}>Cancel</Button>
          <Button type="submit" variant="contained" loading={change.isPending}>Save</Button>
        </DialogActions>
      </form>
    </Dialog>
  );
}
