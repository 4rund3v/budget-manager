import { Alert, Box, Button, Paper, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography } from "@mui/material";
import { useState } from "react";
import { type Entry, type Loan, useCategories, useChange, useLoans } from "../api";
import { EntryForm } from "../EntryForm";
import { AmountInput, DateInput, SelectInput, TextInput, toRupees } from "../fields";
import { FormDialog } from "../FormDialog";
import { formatDate, formatRupees, today } from "../format";
import { RuleDialog, intervals } from "./Recurring";
import { Progress } from "./Savings";

const shortPlan = 6;

export function Loans() {
  const loans = useLoans().data ?? [];
  const [adding, setAdding] = useState(false);
  return (
    <Stack spacing={3}>
      <Stack direction="row" sx={{ alignItems: "center" }}>
        <Typography variant="h5" component="h1" sx={{ mr: "auto" }}>Loans</Typography>
        <Button variant="contained" onClick={() => setAdding(true)}>Add loan</Button>
      </Stack>
      {loans.length === 0 && <Typography color="text.secondary">Add an education, home or car loan to see its interest and finish date. Loans between friends belong under People.</Typography>}
      {loans.map((l) => <LoanCard key={l.id} loan={l} />)}
      {adding && <LoanDialog onClose={() => setAdding(false)} />}
    </Stack>
  );
}

function LoanCard({ loan }: { loan: Loan }) {
  const repayment = useCategories().data?.find((c) => c.name === "Loan repayment");
  const [paying, setPaying] = useState<Partial<Entry>>();
  const [open, setOpen] = useState<"edit" | "stage" | "repeat">();
  const [showAll, setShowAll] = useState(false);
  const close = () => setOpen(undefined);
  const next = loan.plan[0];
  const last = loan.plan.at(-1);
  const link = { loanId: loan.id, ...(repayment && { categoryId: repayment.id }) };
  const facts: [string, string][] = [
    ["Next payment", next ? `${formatRupees(next.payment)} on ${formatDate(next.date)}` : "None"],
    ["Finishes", last ? formatDate(last.date) : "—"],
    ["Interest still to pay", loan.neverEnds ? "—" : formatRupees(loan.interestLeft)],
    ["Interest paid", formatRupees(loan.interestPaid)],
  ];
  return (
    <Paper variant="outlined" component="section" sx={{ p: 2.5 }}>
      <Stack spacing={2}>
        <Stack direction="row" sx={{ alignItems: "center" }}>
          <Box sx={{ mr: "auto" }}>
            <Typography variant="h6" component="h2">{loan.name}</Typography>
            <Typography variant="body2" color="text.secondary">{[loan.lender, `${loan.rate}% a year`].filter(Boolean).join(", ")}</Typography>
          </Box>
          <Button size="small" onClick={() => setOpen("edit")}>Edit</Button>
        </Stack>
        <Typography component="p" sx={{ fontSize: "1.5rem", fontWeight: 700 }}>{formatRupees(loan.owed)} owed</Typography>
        <Progress label="Principal repaid" value={loan.borrowed - loan.principal} target={loan.borrowed} />
        {loan.neverEnds && <Alert severity="error">The payment of {formatRupees(loan.payment)} does not cover the interest, so this loan would never end.</Alert>}
        <Box component="dl" sx={{ m: 0, display: "grid", gridTemplateColumns: { xs: "1fr 1fr", md: "repeat(4, 1fr)" }, gap: 2 }}>
          {facts.map(([label, text]) => (
            <div key={label}>
              <Typography component="dt" variant="body2" color="text.secondary">{label}</Typography>
              <Typography component="dd" sx={{ m: 0 }}>{text}</Typography>
            </div>
          ))}
        </Box>
        <Stack direction="row" useFlexGap spacing={1} sx={{ flexWrap: "wrap" }}>
          <Button variant="contained" onClick={() => setPaying({ kind: "expense", amount: next?.payment ?? loan.payment, note: loan.name, ...link })}>Record payment</Button>
          <Button variant="outlined" onClick={() => setOpen("repeat")}>Repeat automatically</Button>
          <Button variant="outlined" onClick={() => setOpen("stage")}>More borrowed</Button>
        </Stack>
        {loan.plan.length > 0 && (
          <Box sx={{ overflowX: "auto" }}>
            <Table size="small">
              <TableHead>
                <TableRow><TableCell>Upcoming</TableCell><TableCell align="right">Payment</TableCell><TableCell align="right">Interest</TableCell><TableCell align="right">Left after</TableCell></TableRow>
              </TableHead>
              <TableBody>
                {(showAll ? loan.plan : loan.plan.slice(0, shortPlan)).map((p) => (
                  <TableRow key={p.date}>
                    <TableCell>{formatDate(p.date)}</TableCell>
                    <TableCell align="right">{formatRupees(p.payment)}</TableCell>
                    <TableCell align="right">{formatRupees(p.interest)}</TableCell>
                    <TableCell align="right">{formatRupees(p.owed)}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
            {loan.plan.length > shortPlan && <Button size="small" onClick={() => setShowAll(!showAll)}>{showAll ? "Show fewer" : `Show all ${loan.plan.length} payments`}</Button>}
          </Box>
        )}
        <Typography variant="body2" color="text.secondary">Interest is worked out daily, so your bank&rsquo;s figures may differ slightly.</Typography>
      </Stack>
      {paying && <EntryForm preset={paying} onClose={() => setPaying(undefined)} />}
      {open === "edit" && <LoanDialog loan={loan} onClose={close} />}
      {open === "stage" && <StageDialog loan={loan} onClose={close} />}
      {open === "repeat" && <RuleDialog preset={{ name: loan.name, kind: "expense", amount: loan.payment, everyMonths: loan.everyMonths, startsOn: next?.date ?? today(), ...link }} onClose={close} />}
    </Paper>
  );
}

function LoanDialog({ loan, onClose }: { loan?: Loan; onClose: () => void }) {
  const [name, setName] = useState(loan?.name ?? "");
  const [lender, setLender] = useState(loan?.lender ?? "");
  const [rate, setRate] = useState(loan ? String(loan.rate) : "");
  const [borrowed, setBorrowed] = useState("");
  const [borrowedOn, setBorrowedOn] = useState(today());
  const [payment, setPayment] = useState(loan ? String(loan.payment) : "");
  const [payments, setPayments] = useState("");
  const [everyMonths, setEveryMonths] = useState(String(loan?.everyMonths ?? 1));
  const [first, setFirst] = useState(loan?.firstPaymentOn ?? today());
  const change = useChange(onClose);
  const terms = { name, lender, rate: Number(rate), payment: toRupees(payment), everyMonths: Number(everyMonths), firstPaymentOn: first };
  const save = () => change.mutate(loan
    ? { method: "PUT", path: `/loans/${loan.id}`, body: terms }
    : { method: "POST", path: "/loans", body: { ...terms, borrowed: toRupees(borrowed), borrowedOn, payments: Number(payments) } });
  return (
    <FormDialog title={loan ? `Edit ${loan.name}` : "Add loan"} onClose={onClose} onSave={save} change={change}>
      <TextInput required autoFocus label="Name" value={name} onChange={setName} />
      <TextInput label="Lender" value={lender} onChange={setLender} />
      <AmountInput required label="Interest rate (% a year)" value={rate} onChange={setRate} />
      {!loan && (
        <>
          <AmountInput required label="Borrowed (₹)" value={borrowed} onChange={setBorrowed} help="For a loan already running, enter what you owe today." />
          <DateInput required label="Borrowed on" value={borrowedOn} onChange={setBorrowedOn} />
        </>
      )}
      <AmountInput required={loan !== undefined} label="Each payment (₹)" value={payment} onChange={setPayment} help={loan ? undefined : "Leave empty to work it out below."} />
      {!loan && !payment && <AmountInput required label="Number of payments" value={payments} onChange={setPayments} />}
      <SelectInput label="Pay" value={everyMonths} onChange={setEveryMonths} options={intervals.map(([n, text]) => [String(n), text])} />
      <DateInput required label="First payment" value={first} onChange={setFirst} />
    </FormDialog>
  );
}

function StageDialog({ loan, onClose }: { loan: Loan; onClose: () => void }) {
  const [amount, setAmount] = useState("");
  const [date, setDate] = useState(today());
  const change = useChange(onClose);
  return (
    <FormDialog title={`More borrowed on ${loan.name}`} onClose={onClose} change={change}
      onSave={() => change.mutate({ method: "POST", path: `/loans/${loan.id}/disbursements`, body: { amount, date } })}>
      <Typography variant="body2" color="text.secondary">For a loan paid out in stages. If the money reached your bank, also add it there as income.</Typography>
      <AmountInput required autoFocus label="Amount (₹)" value={amount} onChange={setAmount} />
      <DateInput required label="Date" value={date} onChange={setDate} />
    </FormDialog>
  );
}
