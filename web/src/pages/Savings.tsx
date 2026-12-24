import { Box, Button, LinearProgress, List, ListItemButton, ListItemText, Paper, Stack, Typography } from "@mui/material";
import { useState } from "react";
import { Link } from "react-router";
import { type Goal, type Investment, useChange, useSavings } from "../api";
import { AmountInput, DateInput, SelectInput, TextInput, toRupees } from "../fields";
import { FormDialog } from "../FormDialog";
import { formatDate, formatRupees, today } from "../format";
import { NameField } from "../NameField";

const frequencies: [string, string][] = [["", "No plan"], ["monthly", "Every month"], ["yearly", "Every financial year (April to March)"]];

export function Gain({ value, invested }: { value: number; invested: number }) {
  const gain = value - invested;
  if (gain === 0) return null;
  const percent = invested > 0 ? ` (${((Math.abs(gain) / invested) * 100).toFixed(1)}%)` : "";
  return (
    <Typography component="span" variant="body2" sx={{ fontWeight: 600, color: gain > 0 ? "success.main" : "error.main" }}>
      {gain > 0 ? "+" : "−"}{formatRupees(Math.abs(gain))}{percent}
    </Typography>
  );
}

export function Savings() {
  const { goals = [], investments = [] } = useSavings().data ?? {};
  const [addingGoal, setAddingGoal] = useState(false);
  const [addingTo, setAddingTo] = useState<number | "any">();
  const active = investments.filter((i) => !i.archived);
  const total = (key: "value" | "invested") => goals.reduce((sum, g) => sum + g[key], 0);
  return (
    <Stack spacing={3}>
      <Stack direction="row" useFlexGap spacing={1} sx={{ alignItems: "center", flexWrap: "wrap" }}>
        <Typography variant="h5" component="h1" sx={{ mr: "auto" }}>Savings and goals</Typography>
        <Button onClick={() => setAddingGoal(true)}>Add goal</Button>
        <Button variant="contained" onClick={() => setAddingTo("any")}>Add investment</Button>
      </Stack>
      {goals.length === 0 ? (
        <Paper variant="outlined" sx={{ p: 3 }}>
          <Typography variant="h6" component="h2" gutterBottom>Start with a goal</Typography>
          <Typography>
            Add a goal such as Retirement, then add the investments that serve it, such as EPF and PPF.
            If one platform serves two goals, add it twice: &ldquo;Groww, mine&rdquo; and &ldquo;Groww, kid&rdquo;.
          </Typography>
        </Paper>
      ) : (
        <Paper variant="outlined" sx={{ p: 2.5 }}>
          <Typography color="text.secondary">Worth now</Typography>
          <Typography sx={{ fontSize: "2rem", fontWeight: 700, letterSpacing: "-0.02em" }}>{formatRupees(total("value"))}</Typography>
          <Typography component="p">{formatRupees(total("invested"))} put in <Gain value={total("value")} invested={total("invested")} /></Typography>
        </Paper>
      )}
      <Box sx={{ display: "grid", gap: 2, gridTemplateColumns: { xs: "1fr", md: "repeat(2, 1fr)" }, alignItems: "start" }}>
        {goals.map((g) => (
          <GoalCard key={g.id} goal={g} investments={active.filter((i) => i.goalId === g.id)} onAdd={() => setAddingTo(g.id)} />
        ))}
      </Box>
      {addingGoal && <GoalDialog onClose={() => setAddingGoal(false)} />}
      {addingTo !== undefined && <InvestmentDialog goals={goals} {...(addingTo !== "any" && { goalId: addingTo })} onClose={() => setAddingTo(undefined)} />}
    </Stack>
  );
}

/** Progress towards an amount, with the numbers in words. */
export function Progress({ label, value, target }: { label: string; value: number; target: number }) {
  return (
    <div>
      <Stack direction="row" sx={{ justifyContent: "space-between" }}>
        <Typography variant="body2">{label}</Typography>
        <Typography variant="body2" color="text.secondary">{formatRupees(value)} of {formatRupees(target)}</Typography>
      </Stack>
      <LinearProgress aria-label={label} variant="determinate" value={Math.min(100, Math.max(0, (value / target) * 100))} sx={{ mt: 0.5 }} />
    </div>
  );
}

function GoalCard({ goal, investments, onAdd }: { goal: Goal; investments: Investment[]; onAdd: () => void }) {
  const [editing, setEditing] = useState(false);
  const [planning, setPlanning] = useState(false);
  return (
    <Paper variant="outlined" component="section" sx={{ p: 2.5 }}>
      <Stack spacing={1.5}>
        <Stack direction="row" sx={{ alignItems: "center" }}>
          <Typography variant="h6" component="h2" sx={{ mr: "auto" }}>{goal.name}</Typography>
          <Button size="small" onClick={() => setEditing(true)} aria-label={`Edit ${goal.name}`}>Edit</Button>
          {goal.frequency && <Button size="small" onClick={() => setPlanning(true)}>Plan</Button>}
        </Stack>
        <Typography component="p" sx={{ fontSize: "1.5rem", fontWeight: 700 }}>{formatRupees(goal.value)} <Gain value={goal.value} invested={goal.invested} /></Typography>
        {goal.targetAmount > 0 && (
          <Progress label={goal.targetDate ? `Target by ${formatDate(goal.targetDate)}` : "Target"} value={goal.value} target={goal.targetAmount} />
        )}
        {goal.frequency && (goal.planned > 0
          ? <Progress label={goal.frequency === "monthly" ? "Saved this month" : "Saved this financial year"} value={goal.saved} target={goal.planned} />
          : <Typography variant="body2" color="text.secondary">Use Plan to set how much to save.</Typography>)}
        <List disablePadding sx={{ mx: -1 }}>
          {investments.map((i) => (
            <ListItemButton key={i.id} component={Link} to={`/savings/${i.id}`} sx={{ px: 1 }}>
              <ListItemText primary={i.name} secondary={i.platform || undefined} />
              <Box sx={{ textAlign: "right" }}>
                <Typography sx={{ fontVariantNumeric: "tabular-nums" }}>{formatRupees(i.value)}</Typography>
                <Gain value={i.value} invested={i.invested} />
              </Box>
            </ListItemButton>
          ))}
        </List>
        <Button onClick={onAdd} sx={{ alignSelf: "start" }}>Add investment to {goal.name}</Button>
      </Stack>
      {editing && <GoalDialog goal={goal} onClose={() => setEditing(false)} />}
      {planning && <PlanDialog goal={goal} onClose={() => setPlanning(false)} />}
    </Paper>
  );
}

function GoalDialog({ goal, onClose }: { goal?: Goal; onClose: () => void }) {
  const [name, setName] = useState(goal?.name ?? "");
  const [target, setTarget] = useState(goal?.targetAmount ? String(goal.targetAmount) : "");
  const [targetDate, setTargetDate] = useState(goal?.targetDate ?? "");
  const [frequency, setFrequency] = useState<string>(goal?.frequency ?? "");
  const change = useChange(onClose);
  const save = () => change.mutate({
    method: goal ? "PUT" : "POST", path: goal ? `/goals/${goal.id}` : "/goals",
    body: { name, targetAmount: toRupees(target), targetDate, frequency },
  });
  return (
    <FormDialog title={goal ? `Edit ${goal.name}` : "Add goal"} onClose={onClose} onSave={save} change={change}>
      <TextInput required autoFocus label="Name" value={name} onChange={setName} help="Such as Retirement or Kid's future" />
      <AmountInput label="Target amount (₹, optional)" value={target} onChange={setTarget} />
      <DateInput label="Target date (optional)" value={targetDate} onChange={setTargetDate} />
      <SelectInput label="Saving plan" value={frequency} onChange={setFrequency} options={frequencies} />
    </FormDialog>
  );
}

function PlanDialog({ goal, onClose }: { goal: Goal; onClose: () => void }) {
  const [amount, setAmount] = useState(goal.planned ? String(goal.planned) : "");
  const [from, setFrom] = useState(goal.periodStart);
  const [once, setOnce] = useState("no");
  const change = useChange(onClose);
  const period = goal.frequency === "monthly" ? "month" : "financial year";
  const save = () => change.mutate({ method: "POST", path: `/goals/${goal.id}/targets`, body: { startsOn: from, amount, once: once === "yes" } });
  return (
    <FormDialog title={`Plan for ${goal.name}`} onClose={onClose} onSave={save} change={change}>
      <AmountInput required autoFocus label={`Amount each ${period} (₹)`} value={amount} onChange={setAmount} />
      <DateInput required label="Any day in the first period" value={from} onChange={setFrom} />
      <SelectInput label="Applies to" value={once} onChange={setOnce} options={[["no", `Every ${period} from then on`], ["yes", `Only that ${period}`]]} />
      {goal.targets.length > 0 && (
        <Typography variant="body2" component="div">
          Set so far:
          {goal.targets.map((t) => (
            <div key={`${t.startsOn}${String(t.once)}`}>{t.once ? "Only" : "From"} {formatDate(t.startsOn)}: {formatRupees(t.amount)}</div>
          ))}
        </Typography>
      )}
    </FormDialog>
  );
}

export function InvestmentDialog({ goals, goalId, investment, onClose }: { goals: Goal[]; goalId?: number; investment?: Investment; onClose: () => void }) {
  const [name, setName] = useState(investment?.name ?? "");
  const [platform, setPlatform] = useState(investment?.platform ?? "");
  const [goal, setGoal] = useState(String(investment?.goalId ?? goalId ?? ""));
  const [invested, setInvested] = useState(investment ? String(investment.openingInvested) : "");
  const [value, setValue] = useState(investment ? String(investment.openingValue) : "");
  const change = useChange(onClose);
  const send = (archived: boolean) => change.mutate({
    method: investment ? "PUT" : "POST", path: investment ? `/investments/${investment.id}` : "/investments",
    body: {
      name, platform, goalId: Number(goal), openingInvested: toRupees(invested), openingValue: toRupees(value || invested),
      ...(investment ? { archived } : { openedOn: today() }),
    },
  });
  const when = investment ? `on ${formatDate(investment.openedOn)}` : "so far";
  return (
    <FormDialog title={investment ? `Edit ${investment.name}` : "Add investment"} onClose={onClose} onSave={() => send(investment?.archived ?? false)} change={change}
      extra={investment && (
        <Button color="error" sx={{ mr: "auto" }} disabled={change.isPending || (!investment.archived && investment.value !== 0)} onClick={() => send(!investment.archived)}>
          {investment.archived ? "Reopen" : "Close"}
        </Button>
      )}>
      <TextInput required autoFocus label="Name" value={name} onChange={setName} help="Such as EPF, My PPF or Kid's mutual funds" />
      <TextInput label="Platform" value={platform} onChange={setPlatform} help="Such as Groww, Zerodha, EPFO or your bank" />
      <NameField label="Goal" noun="goal" path="/goals" required value={goal} onChange={setGoal} options={goals} />
      <AmountInput required label={`Put in ${when} (₹)`} value={invested} onChange={setInvested} />
      <AmountInput label={`Worth ${investment ? when : "now"} (₹)`} value={value} onChange={setValue} help="Leave empty if it is the same." />
      {investment && investment.value !== 0 && <Typography variant="body2" color="text.secondary">You can close it once it is worth zero.</Typography>}
    </FormDialog>
  );
}
