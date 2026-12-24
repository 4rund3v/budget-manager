import {
  Button, IconButton, List, ListItem, ListItemText, Paper, Skeleton, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography,
} from "@mui/material";
import DeleteOutline from "@mui/icons-material/DeleteOutlined";
import { Suspense, lazy, useState } from "react";
import { useParams } from "react-router";
import { type Entry, type Investment, useChange, useEntries, useHistory, usePeople, useSavings } from "../api";
import { EntryForm } from "../EntryForm";
import { EntryList } from "../EntryList";
import { AmountInput, DateInput, TextInput, toRupees } from "../fields";
import { FormDialog } from "../FormDialog";
import { formatDate, formatRupees, today } from "../format";
import { NameField } from "../NameField";
import { RuleDialog } from "./Recurring";
import { Gain, InvestmentDialog } from "./Savings";

const ValueChart = lazy(() => import("./ValueChart"));

export function InvestmentPage() {
  const { id = "" } = useParams();
  const savings = useSavings().data;
  const investment = savings?.investments.find((i) => String(i.id) === id);
  const history = useHistory(id).data;
  const entries = useEntries(`investment=${id}`);
  const people = usePeople().data ?? [];
  const [entry, setEntry] = useState<Partial<Entry>>();
  const [open, setOpen] = useState<"value" | "contribution" | "repeat" | "edit">();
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
        <Typography component="p">{formatRupees(investment.invested)} put in <Gain value={investment.value} invested={investment.invested} /></Typography>
        <Typography variant="body2" color="text.secondary">Value last updated {formatDate(investment.valuedOn)}</Typography>
        <Stack direction="row" useFlexGap spacing={1} sx={{ mt: 2, flexWrap: "wrap" }}>
          <Button variant="contained" onClick={() => setEntry({ kind: "saving", investmentId: investment.id })}>Add money</Button>
          <Button variant="outlined" onClick={() => setOpen("value")}>Update value</Button>
          <Button variant="outlined" onClick={() => setOpen("contribution")}>From salary or someone else</Button>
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
          <Typography variant="h6" component="h2" gutterBottom>From salary or someone else</Typography>
          <Paper variant="outlined">
            <List disablePadding>
              {history.contributions.map((c) => (
                <ListItem key={c.id} sx={{ gap: 1 }}>
                  <ListItemText primary={people.find((p) => p.id === c.personId)?.name ?? "Salary or employer"} secondary={[formatDate(c.date), c.note].filter(Boolean).join(" · ")} />
                  <Typography>{formatRupees(c.amount)}</Typography>
                  <IconButton aria-label={`Delete contribution of ${formatRupees(c.amount)}`} disabled={change.isPending}
                    onClick={() => { if (confirm("Delete this contribution?")) change.mutate({ method: "DELETE", path: `/contributions/${c.id}` }); }}>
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
      {open === "contribution" && <ContributionDialog investment={investment} onClose={close} />}
      {open === "repeat" && <RuleDialog preset={{ name: investment.name, kind: "saving", investmentId: investment.id }} onClose={close} />}
      {open === "edit" && <InvestmentDialog goals={savings.goals} investment={investment} onClose={close} />}
    </Stack>
  );
}

function ValueDialog({ investment, onClose }: { investment: Investment; onClose: () => void }) {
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

function ContributionDialog({ investment, onClose }: { investment: Investment; onClose: () => void }) {
  const [amount, setAmount] = useState("");
  const [date, setDate] = useState(today());
  const [person, setPerson] = useState("");
  const [note, setNote] = useState("");
  const [clientKey] = useState(() => crypto.randomUUID());
  const people = usePeople().data ?? [];
  const change = useChange(onClose);
  return (
    <FormDialog title={`Add to ${investment.name}`} onClose={onClose} change={change}
      onSave={() => change.mutate({ method: "POST", path: `/investments/${investment.id}/contributions`, body: { amount, date, personId: Number(person), note, clientKey } })}>
      <Typography variant="body2" color="text.secondary">For EPF taken from your salary, or money from your wife. It raises the goal and stays out of your balances and reports.</Typography>
      <AmountInput required autoFocus label="Amount (₹)" value={amount} onChange={setAmount} />
      <NameField label="From (empty for salary or employer)" noun="person" path="/people" value={person} onChange={setPerson} options={people} />
      <DateInput required label="Date" value={date} onChange={setDate} />
      <TextInput label="Note" value={note} onChange={setNote} />
    </FormDialog>
  );
}
