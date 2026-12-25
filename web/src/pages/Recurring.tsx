import {
  Alert, Button, Dialog, DialogActions, DialogContent, DialogTitle, FormControlLabel, List, ListItem, ListItemText,
  MenuItem, Paper, Stack, Switch, TextField, Typography,
} from "@mui/material";
import { useState } from "react";
import { type RecurringRule, errorText, useAccounts, useCategories, useChange, useRecurring, useSavings } from "../api";
import { inOrder } from "../categories";
import { DateInput, SelectInput } from "../fields";
import { addDays, formatDate, formatRupees, nextDate, today } from "../format";

export const intervals: [number, string][] = [[1, "Every month"], [3, "Every 3 months"], [6, "Every 6 months"], [12, "Every year"]];
const intervalText = (months: number) => intervals.find(([n]) => n === months)?.[1] ?? `Every ${months} months`;

/** The amount that applies today, or the first one if the item has not started. */
const currentAmount = (rule: RecurringRule) =>
  (rule.amounts.findLast((a) => a.from <= today()) ?? rule.amounts[0])?.amount ?? 0;

const schedule = (rule: RecurringRule) => {
  const next = nextDate(rule.startsOn, rule.everyMonths);
  if (rule.endsOn && next > rule.endsOn) return `stopped after ${formatDate(rule.endsOn)}`;
  return `next on ${formatDate(next)}${rule.endsOn ? `, ends ${formatDate(rule.endsOn)}` : ""}`;
};

export function Recurring() {
  const rules = useRecurring().data ?? [];
  const [adding, setAdding] = useState(false);
  const [editing, setEditing] = useState<RecurringRule>();
  const [pricing, setPricing] = useState<RecurringRule>();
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
              <ListItem key={rule.id} divider sx={{ gap: 1, flexWrap: "wrap", "&:last-child": { borderBottom: 0 } }}>
                <ListItemText primary={rule.name} sx={{ minWidth: 180 }}
                  secondary={`${intervalText(rule.everyMonths)}, ${schedule(rule)}${rule.autoPost ? "" : ", asks for the amount"}`} />
                <Typography sx={{ fontVariantNumeric: "tabular-nums" }}>
                  {rule.kind === "income" ? "+" : ""}{formatRupees(currentAmount(rule))}
                </Typography>
                <Button size="small" aria-label={`Edit ${rule.name}`} onClick={() => setEditing(rule)}>Edit</Button>
                <Button size="small" aria-label={`New amount for ${rule.name}`} onClick={() => setPricing(rule)}>New amount</Button>
              </ListItem>
            ))}
          </List>
        </Paper>
      )}
      {adding && <RuleDialog onClose={() => setAdding(false)} />}
      {editing && <RuleDialog rule={editing} onClose={() => setEditing(undefined)} />}
      {pricing && <ChangeRule rule={pricing} onClose={() => setPricing(undefined)} />}
    </Stack>
  );
}

type RulePreset = Partial<Omit<RecurringRule, "id" | "amounts">> & { amount?: number };

/** Adds a recurring item, or edits one if `rule` is given. */
export function RuleDialog({ rule, preset = { ...rule, ...(rule && { amount: currentAmount(rule) }) }, onClose }: { rule?: RecurringRule; preset?: RulePreset; onClose: () => void }) {
  const [name, setName] = useState(preset.name ?? "");
  const [kind, setKind] = useState<RecurringRule["kind"]>(preset.kind ?? "expense");
  const [amount, setAmount] = useState(preset.amount ? String(preset.amount) : "");
  const [accountId, setAccountId] = useState(String(preset.accountId ?? ""));
  const [categoryId, setCategoryId] = useState(String(preset.categoryId ?? ""));
  const [investmentId, setInvestmentId] = useState(String(preset.investmentId ?? ""));
  const [everyMonths, setEveryMonths] = useState(preset.everyMonths ?? 1);
  // While editing, the next date follows the interval until the user picks one.
  const [pickedDate, setStartsOn] = useState(rule ? undefined : (preset.startsOn ?? today()));
  const startsOn = pickedDate ?? nextDate(preset.startsOn ?? today(), everyMonths);
  const [endsOn, setEndsOn] = useState(preset.endsOn ?? "");
  const investments = (useSavings().data?.investments ?? []).filter((i) => !i.archived || i.id === preset.investmentId);
  const saving = kind === "saving";
  const [autoPost, setAutoPost] = useState(preset.autoPost ?? true);
  const accounts = (useAccounts().data ?? []).filter((a) => !a.archived || a.id === preset.accountId);
  const categories = inOrder((useCategories().data ?? []).filter((c) => c.kind === kind && ((!c.archived && !c.isLoan) || c.id === preset.categoryId)));
  const change = useChange(onClose);
  const lastTime = endsOn !== "" && endsOn >= startsOn && startsOn !== "" && nextDate(startsOn, everyMonths, addDays(startsOn, 1)) > endsOn;
  const save = () => change.mutate({
    method: rule ? "PUT" : "POST", path: rule ? `/recurring/${rule.id}` : "/recurring",
    body: { name, kind, amount, accountId: Number(accountId), categoryId: saving ? 0 : Number(categoryId), investmentId: saving ? Number(investmentId) : 0, loanId: kind === "expense" ? (preset.loanId ?? 0) : 0, everyMonths, startsOn, endsOn, autoPost },
  });
  return (
    <Dialog open fullWidth maxWidth="xs" onClose={onClose}>
      <form onSubmit={(e) => { e.preventDefault(); save(); }}>
        <DialogTitle>{rule ? `Edit ${rule.name}` : "Add recurring item"}</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ pt: 1 }}>
            <TextField required autoFocus label="Name" value={name} onChange={(e) => setName(e.target.value)} />
            <TextField select label="Kind" disabled={rule !== undefined} value={kind} onChange={(e) => { setKind(e.target.value as typeof kind); setCategoryId(""); }}>
              <MenuItem value="expense">Expense</MenuItem>
              <MenuItem value="income">Income</MenuItem>
              <MenuItem value="saving">Saving, such as a SIP</MenuItem>
            </TextField>
            <TextField required label="Amount (₹)" value={amount} onChange={(e) => setAmount(e.target.value)}
              slotProps={{ htmlInput: { inputMode: "decimal" } }} helperText={rule ? "Applies from the next date. Entries already added do not change." : undefined} />
            {saving
              ? <SelectInput required label="Investment" value={investmentId} onChange={setInvestmentId} options={investments.map((i) => [String(i.id), i.name])} />
              : <SelectInput required label="Category" value={categoryId} onChange={setCategoryId} options={categories.map((c) => [String(c.id), c.parentId ? `– ${c.name}` : c.name])} />}
            <TextField select required label="Account" value={accountId} onChange={(e) => setAccountId(e.target.value)}>
              {accounts.map((a) => <MenuItem key={a.id} value={String(a.id)}>{a.name}</MenuItem>)}
            </TextField>
            <TextField select label="Repeats" value={everyMonths} onChange={(e) => setEveryMonths(Number(e.target.value))}>
              {!intervals.some(([n]) => n === everyMonths) && <MenuItem value={everyMonths}>{intervalText(everyMonths)}</MenuItem>}
              {intervals.map(([n, text]) => <MenuItem key={n} value={n}>{text}</MenuItem>)}
            </TextField>
            <TextField required type="date" label={rule ? "Next date" : "First date"} value={startsOn} onChange={(e) => setStartsOn(e.target.value)}
              slotProps={{ inputLabel: { shrink: true } }}
              helperText={startsOn < today() ? "Everything due since this date will be added now." : undefined} />
            {rule && <DateInput label="Ends on (optional)" value={endsOn} onChange={setEndsOn} help={lastTime ? "It will be added only once more. Clear this date to keep it repeating." : undefined} />}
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
        <DialogTitle>New amount for {rule.name}</DialogTitle>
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
