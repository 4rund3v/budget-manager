import {
  Alert, Button, Dialog, DialogActions, DialogContent, DialogTitle, FormControlLabel, List, ListItem, ListItemText,
  MenuItem, Paper, Stack, Switch, TextField, Typography,
} from "@mui/material";
import { useState } from "react";
import { type RecurringRule, errorText, useAccounts, useCategories, useChange, useRecurring, useSavings } from "../api";
import { SelectInput } from "../fields";
import { formatDate, formatRupees, today } from "../format";

export const intervals: [number, string][] = [[1, "Every month"], [3, "Every 3 months"], [6, "Every 6 months"], [12, "Every year"]];
const intervalText = (months: number) => intervals.find(([n]) => n === months)?.[1] ?? `Every ${months} months`;

/** The amount that applies today, or the first one if the item has not started. */
const currentAmount = (rule: RecurringRule) =>
  (rule.amounts.findLast((a) => a.from <= today()) ?? rule.amounts[0])?.amount ?? 0;

export function Recurring() {
  const rules = useRecurring().data ?? [];
  const [adding, setAdding] = useState(false);
  const [editing, setEditing] = useState<RecurringRule>();
  return (
    <Stack spacing={2}>
      <Stack direction="row" sx={{ justifyContent: "space-between", alignItems: "center" }}>
        <Typography variant="h5" component="h1">Recurring</Typography>
        <Button onClick={() => setAdding(true)}>Add recurring item</Button>
      </Stack>
      {rules.length === 0 ? <Typography color="text.secondary">Add your salary, rent and regular bills here.</Typography> : (
        <Paper variant="outlined">
          <List disablePadding>
            {rules.map((rule) => (
              <ListItem key={rule.id} divider sx={{ gap: 1, "&:last-child": { borderBottom: 0 } }}>
                <ListItemText primary={rule.name}
                  secondary={`${intervalText(rule.everyMonths)} from ${formatDate(rule.startsOn)}${rule.endsOn ? `, ends ${formatDate(rule.endsOn)}` : ""}${rule.autoPost ? "" : ", asks for the amount"}`} />
                <Typography sx={{ fontVariantNumeric: "tabular-nums" }}>
                  {rule.kind === "income" ? "+" : ""}{formatRupees(currentAmount(rule))}
                </Typography>
                <Button size="small" onClick={() => setEditing(rule)}>Change</Button>
              </ListItem>
            ))}
          </List>
        </Paper>
      )}
      {adding && <RuleDialog onClose={() => setAdding(false)} />}
      {editing && <ChangeRule rule={editing} onClose={() => setEditing(undefined)} />}
    </Stack>
  );
}

type RulePreset = Partial<Omit<RecurringRule, "id" | "amounts">> & { amount?: number };

export function RuleDialog({ preset = {}, onClose }: { preset?: RulePreset; onClose: () => void }) {
  const [name, setName] = useState(preset.name ?? "");
  const [kind, setKind] = useState<RecurringRule["kind"]>(preset.kind ?? "expense");
  const [amount, setAmount] = useState(preset.amount ? String(preset.amount) : "");
  const [accountId, setAccountId] = useState("");
  const [categoryId, setCategoryId] = useState(String(preset.categoryId ?? ""));
  const [investmentId, setInvestmentId] = useState(String(preset.investmentId ?? ""));
  const [everyMonths, setEveryMonths] = useState(preset.everyMonths ?? 1);
  const [startsOn, setStartsOn] = useState(preset.startsOn ?? today());
  const investments = (useSavings().data?.investments ?? []).filter((i) => !i.archived);
  const saving = kind === "saving";
  const [autoPost, setAutoPost] = useState(true);
  const accounts = (useAccounts().data ?? []).filter((a) => !a.archived);
  const categories = (useCategories().data ?? []).filter((c) => c.kind === kind && !c.archived && !c.isLoan);
  const change = useChange(onClose);
  const save = () => change.mutate({
    method: "POST", path: "/recurring",
    body: { name, kind, amount, accountId: Number(accountId), categoryId: saving ? 0 : Number(categoryId), investmentId: saving ? Number(investmentId) : 0, loanId: kind === "expense" ? (preset.loanId ?? 0) : 0, everyMonths, startsOn, autoPost },
  });
  return (
    <Dialog open fullWidth maxWidth="xs" onClose={onClose}>
      <form onSubmit={(e) => { e.preventDefault(); save(); }}>
        <DialogTitle>Add recurring item</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ pt: 1 }}>
            <TextField required autoFocus label="Name" value={name} onChange={(e) => setName(e.target.value)} />
            <TextField select label="Kind" value={kind} onChange={(e) => { setKind(e.target.value as typeof kind); setCategoryId(""); }}>
              <MenuItem value="expense">Expense</MenuItem>
              <MenuItem value="income">Income</MenuItem>
              <MenuItem value="saving">Saving, such as a SIP</MenuItem>
            </TextField>
            <TextField required label="Amount (₹)" value={amount} onChange={(e) => setAmount(e.target.value)}
              slotProps={{ htmlInput: { inputMode: "decimal" } }} />
            {saving
              ? <SelectInput required label="Investment" value={investmentId} onChange={setInvestmentId} options={investments.map((i) => [String(i.id), i.name])} />
              : <SelectInput required label="Category" value={categoryId} onChange={setCategoryId} options={categories.map((c) => [String(c.id), c.name])} />}
            <TextField select required label="Account" value={accountId} onChange={(e) => setAccountId(e.target.value)}>
              {accounts.map((a) => <MenuItem key={a.id} value={String(a.id)}>{a.name}</MenuItem>)}
            </TextField>
            <TextField select label="Repeats" value={everyMonths} onChange={(e) => setEveryMonths(Number(e.target.value))}>
              {intervals.map(([n, text]) => <MenuItem key={n} value={n}>{text}</MenuItem>)}
            </TextField>
            <TextField required type="date" label="First date" value={startsOn} onChange={(e) => setStartsOn(e.target.value)}
              slotProps={{ inputLabel: { shrink: true } }}
              helperText={startsOn < today() ? "Everything due since this date will be added now." : undefined} />
            <FormControlLabel label="Same amount each time, so add it automatically"
              control={<Switch checked={autoPost} onChange={(e) => setAutoPost(e.target.checked)} />} />
            {change.error && <Alert severity="error">{errorText(change.error)}</Alert>}
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={onClose}>Cancel</Button>
          <Button type="submit" variant="contained" loading={change.isPending}>Save</Button>
        </DialogActions>
      </form>
    </Dialog>
  );
}

function ChangeRule({ rule, onClose }: { rule: RecurringRule; onClose: () => void }) {
  const [amount, setAmount] = useState(String(currentAmount(rule)));
  const [from, setFrom] = useState(today() < rule.startsOn ? rule.startsOn : today());
  const change = useChange(onClose);
  return (
    <Dialog open fullWidth maxWidth="xs" onClose={onClose}>
      <form onSubmit={(e) => { e.preventDefault(); change.mutate({ method: "POST", path: `/recurring/${rule.id}/amounts`, body: { amount, from } }); }}>
        <DialogTitle>Change {rule.name}</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ pt: 1 }}>
            <TextField required autoFocus label="New amount (₹)" value={amount} onChange={(e) => setAmount(e.target.value)}
              slotProps={{ htmlInput: { inputMode: "decimal" } }} />
            <TextField required type="date" label="From" value={from} onChange={(e) => setFrom(e.target.value)}
              slotProps={{ inputLabel: { shrink: true } }} helperText="Entries already added do not change." />
            {change.error && <Alert severity="error">{errorText(change.error)}</Alert>}
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button color="error" sx={{ mr: "auto" }} disabled={change.isPending}
            onClick={() => { if (confirm(`Stop ${rule.name} after ${formatDate(from)}?`)) change.mutate({ method: "POST", path: `/recurring/${rule.id}/end`, body: { endsOn: from } }); }}>
            Stop after this date
          </Button>
          <Button onClick={onClose}>Cancel</Button>
          <Button type="submit" variant="contained" loading={change.isPending}>Save</Button>
        </DialogActions>
      </form>
    </Dialog>
  );
}
