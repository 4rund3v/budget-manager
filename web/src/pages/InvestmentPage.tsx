import {
  Box, Button, IconButton, List, ListItem, ListItemText, Paper, Skeleton, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography,
} from "@mui/material";
import DeleteOutline from "@mui/icons-material/DeleteOutlined";
import { Suspense, lazy, useState } from "react";
import { useParams } from "react-router";
import { type Entry, type Investment, useChange, useEntries, useHistory, usePeople, useSavings } from "../api";
import { AddMoney } from "../AddMoney";
import { EntryForm } from "../EntryForm";
import { EntryList } from "../EntryList";
import { AmountInput, DateInput, toRupees } from "../fields";
import { FormDialog } from "../FormDialog";
import { formatDate, formatRupees, today } from "../format";
import { RuleDialog } from "./Recurring";
import { Gain, InvestmentDialog } from "./Goals";
import { Shares } from "./Investments";

const ValueChart = lazy(() => import("./ValueChart"));

export function InvestmentPage() {
  const { id = "" } = useParams();
  const savings = useSavings().data;
  const investment = savings?.investments.find((i) => String(i.id) === id);
  const history = useHistory(id).data;
  const entries = useEntries(`investment=${id}`);
  const people = usePeople().data ?? [];
  const [entry, setEntry] = useState<Partial<Entry>>();
  const [open, setOpen] = useState<"money" | "interest" | "value" | "repeat" | "edit">();
  const change = useChange();
  if (!savings || !investment) return null;
  const close = () => setOpen(undefined);
  const goal = savings.goals.find((g) => g.id === investment.goalId);
  return (
    <Stack spacing={3}>
      <Stack direction="row" sx={{ alignItems: "center" }}>
        <div>
          <Typography variant="h5" component="h1">{investment.name}</Typography>
          <Typography color="text.secondary">{[investment.platform, `for ${goal?.name ?? ""}`].filter(Boolean).join(", ")}</Typography>
        </div>
        <Button sx={{ ml: "auto" }} onClick={() => setOpen("edit")}>Edit</Button>
      </Stack>
      <Paper variant="outlined" sx={{ p: 2.5 }}>
        <Typography color="text.secondary">Worth</Typography>
        <Typography sx={{ fontSize: "2rem", fontWeight: 700 }}>{formatRupees(investment.value)}</Typography>
        <Gain value={investment.value} invested={investment.invested} />
        <Typography variant="body2" color="text.secondary">Value last updated {formatDate(investment.valuedOn)}</Typography>
        {investment.expectedReturn > 0 && <Typography variant="body2" color="text.secondary">Expected to grow {investment.expectedReturn}% a year, about {formatRupees(yearlyReturn(investment))} in the next one</Typography>}
        <Box sx={{ mt: 1.5, maxWidth: 360 }}><Shares investment={investment} /></Box>
        <Stack direction="row" useFlexGap spacing={1} sx={{ mt: 2, flexWrap: "wrap" }}>
          <Button variant="contained" onClick={() => setOpen("money")}>Add money</Button>
          {investment.paysInterest && <Button variant="outlined" onClick={() => setOpen("interest")}>Add interest</Button>}
          <Button variant="outlined" onClick={() => setOpen("value")}>Update value</Button>
          <Button variant="outlined" onClick={() => setOpen("repeat")}>Repeat automatically</Button>
          <Button color="inherit" onClick={() => setEntry({ kind: "withdrawal", investmentId: investment.id })}>Withdraw</Button>
        </Stack>
      </Paper>
      {history && history.growth.length > 1 && (
        <section>
          <Typography variant="h6" component="h2" gutterBottom>Growth</Typography>
          <Paper variant="outlined" sx={{ p: 1, overflowX: "auto" }}>
            {new Set(history.growth.map((g) => g.date)).size > 1 && (
              <Suspense fallback={<Skeleton variant="rounded" height={220} />}><ValueChart growth={history.growth} /></Suspense>
            )}
            <Table size="small">
              <TableHead>
                <TableRow><TableCell>Date</TableCell><TableCell align="right">Worth</TableCell><TableCell align="right">Added</TableCell><TableCell align="right">Interest or gain</TableCell></TableRow>
              </TableHead>
              <TableBody>
                {history.growth.toReversed().map((g, i) => (
                  <TableRow key={`${g.date}/${i}`}>
                    <TableCell>{formatDate(g.date)}</TableCell>
                    <TableCell align="right">{formatRupees(g.value)}</TableCell>
                    <TableCell align="right">{formatRupees(g.added)}</TableCell>
                    <TableCell align="right">{formatRupees(g.gain)}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </Paper>
        </section>
      )}
      {history && history.contributions.length > 0 && (
        <section>
          <Typography variant="h6" component="h2" gutterBottom>Interest and money from others</Typography>
          <Paper variant="outlined">
            <List disablePadding>
              {history.contributions.map((c) => (
                <ListItem key={c.id} sx={{ gap: 1 }}>
                  <ListItemText primary={c.interest ? "Interest" : people.find((p) => p.id === c.personId)?.name ?? "Salary or employer"} secondary={[c.opening ? "Part of the first amount" : formatDate(c.date), c.note].filter(Boolean).join(" · ")} />
                  <Typography>{formatRupees(c.amount)}</Typography>
                  <IconButton aria-label={`Delete ${c.interest ? "interest" : "contribution"} of ${formatRupees(c.amount)}`} disabled={change.isPending}
                    onClick={() => { if (confirm(c.interest ? "Delete this interest?" : "Delete this contribution?")) change.mutate({ method: "DELETE", path: `/contributions/${c.id}` }); }}>
                    <DeleteOutline />
                  </IconButton>
                </ListItem>
              ))}
            </List>
          </Paper>
        </section>
      )}
      <section>
        <Typography variant="h6" component="h2" gutterBottom>From your accounts</Typography>
        {entries.data && <EntryList entries={entries.data} />}
      </section>
      {entry && <EntryForm preset={entry} onClose={() => setEntry(undefined)} />}
      {open === "value" && <ValueDialog investment={investment} onClose={close} />}
      {open === "interest" && <InterestDialog investment={investment} onClose={close} />}
      {open === "money" && <AddMoney investment={investment} onClose={close} />}
      {open === "repeat" && <RuleDialog preset={{ name: investment.name, kind: "saving", investmentId: investment.id }} onClose={close} />}
      {open === "edit" && <InvestmentDialog goals={savings.goals} investment={investment} onClose={close} />}
    </Stack>
  );
}

const yearlyReturn = (i: Investment) => Math.round((i.value * i.expectedReturn) / 100);

function InterestDialog({ investment, onClose }: { investment: Investment; onClose: () => void }) {
  const estimate = yearlyReturn(investment);
  const [amount, setAmount] = useState(estimate > 0 ? String(estimate) : "");
  const [date, setDate] = useState(today());
  const [clientKey] = useState(() => crypto.randomUUID());
  const change = useChange(onClose);
  // A value entered later already includes the interest. The start is not such a value.
  const included = date <= investment.valuedOn && investment.valuedOn > investment.openedOn;
  return (
    <FormDialog title={`Interest on ${investment.name}`} onClose={onClose} change={change}
      onSave={() => change.mutate({ method: "POST", path: `/investments/${investment.id}/contributions`, body: { amount, date, interest: true, clientKey } })}>
      <AmountInput required autoFocus label="Interest (₹)" value={amount} onChange={setAmount}
        help={estimate > 0 ? `Filled in with ${investment.expectedReturn}% of ${formatRupees(investment.value)}. Change it to the amount in your passbook.` : "The amount in your passbook."} />
      <DateInput required label="Added on" value={date} onChange={setDate} />
      <Typography variant="body2" color="text.secondary">It raises the balance, so next year&rsquo;s interest is earned on it too. It does not count as your income or saving.</Typography>
      {included && <Typography variant="body2">You entered a value on {formatDate(investment.valuedOn)}, which is taken to include interest up to then. The balance will not change.</Typography>}
    </FormDialog>
  );
}

export function ValueDialog({ investment, onClose }: { investment: Investment; onClose: () => void }) {
  const [value, setValue] = useState("");
  const [date, setDate] = useState(today());
  const change = useChange(onClose);
  return (
    <FormDialog title={`What is ${investment.name} worth?`} onClose={onClose} change={change}
      onSave={() => change.mutate({ method: "POST", path: `/investments/${investment.id}/values`, body: { value: toRupees(value), date } })}>
      <AmountInput required autoFocus label="Worth (₹)" value={value} onChange={setValue} help="Include money added on that day." />
      <DateInput required label="On" value={date} onChange={setDate} />
    </FormDialog>
  );
}
