import AddCircle from "@mui/icons-material/AddCircle";
import { Alert, Box, Button, IconButton, LinearProgress, List, ListItemButton, ListItemText, Paper, Stack, Typography } from "@mui/material";
import { useState } from "react";
import { Link } from "react-router";
import { type Goal, type Investment, useChange, usePeople, useSavings } from "../api";
import { AddMoney } from "../AddMoney";
import { AmountInput, DateInput, SelectInput, TextInput, toRupees } from "../fields";
import { FormDialog } from "../FormDialog";
import { formatDate, formatMonth, formatRupees, today } from "../format";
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

export function Goals() {
  const { goals = [], investments = [] } = useSavings().data ?? {};
  const [addingGoal, setAddingGoal] = useState(false);
  const [addingTo, setAddingTo] = useState<number>();
  const active = investments.filter((i) => !i.archived);
  return (
    <Stack spacing={3}>
      <Stack direction="row" useFlexGap spacing={1} sx={{ alignItems: "center", flexWrap: "wrap" }}>
        <Typography variant="h5" component="h1" sx={{ mr: "auto" }}>Goals</Typography>
        <Button variant="contained" onClick={() => setAddingGoal(true)}>Add goal</Button>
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
        <WorthSummary goals={goals} />
      )}
      <Box sx={{ display: "grid", gap: 2, gridTemplateColumns: { xs: "minmax(0, 1fr)", sm: "repeat(auto-fit, minmax(330px, 1fr))" } }}>
        {[...goals].sort((a, b) => (a.personId ?? 0) - (b.personId ?? 0)).map((g) => (
          <GoalCard key={g.id} goal={g} investments={active.filter((i) => i.goalId === g.id)} onAdd={() => setAddingTo(g.id)} />
        ))}
      </Box>
      {addingGoal && <GoalDialog onClose={() => setAddingGoal(false)} />}
      {addingTo !== undefined && <InvestmentDialog goals={goals} goalId={addingTo} onClose={() => setAddingTo(undefined)} />}
    </Stack>
  );
}

/** What the user's own investments are worth, with other people's kept apart. */
export function WorthSummary({ goals }: { goals: Goal[] }) {
  const people = usePeople().data ?? [];
  const sum = (list: Goal[], key: "value" | "invested") => list.reduce((total, g) => total + g[key], 0);
  const mine = goals.filter((g) => !g.personId);
  const owners = people.map((p) => ({ ...p, goals: goals.filter((g) => g.personId === p.id) })).filter((p) => p.goals.length > 0);
  const figures = [{ id: 0, name: owners.length > 0 ? "Yours, worth now" : "Worth now", goals: mine }, ...owners];
  return (
    <Paper variant="outlined" sx={{ p: 2.5, display: "flex", flexWrap: "wrap", columnGap: 6, rowGap: 2 }}>
      {figures.map(({ id, name, goals: list }) => (
        <div key={id}>
          <Typography color="text.secondary">{name}</Typography>
          <Typography sx={{ fontSize: "2rem", fontWeight: 700, letterSpacing: "-0.02em" }}>{formatRupees(sum(list, "value"))}</Typography>
          <Typography component="p">{formatRupees(sum(list, "invested"))} put in <Gain value={sum(list, "value")} invested={sum(list, "invested")} /></Typography>
        </div>
      ))}
    </Paper>
  );
}

/** Progress towards an amount, with the numbers in words. */
export function Progress({ label, value, target }: { label: string; value: number; target: number }) {
  return (
    <div>
      <Stack direction="row" useFlexGap sx={{ justifyContent: "space-between", flexWrap: "wrap", columnGap: 1 }}>
        <Typography variant="body2">{label}</Typography>
        <Typography variant="body2" color="text.secondary">{formatRupees(value)} of {formatRupees(target)} ({((value / target) * 100).toFixed(0)}%)</Typography>
      </Stack>
      <LinearProgress aria-label={label} variant="determinate" value={Math.min(100, Math.max(0, (value / target) * 100))} sx={{ mt: 0.5 }} />
    </div>
  );
}

function GoalCard({ goal, investments, onAdd }: { goal: Goal; investments: Investment[]; onAdd: () => void }) {
  const [editing, setEditing] = useState(false);
  const [planning, setPlanning] = useState(false);
  const [adding, setAdding] = useState<Investment>();
  const late = goal.targetDate && goal.targetDate < today() && goal.value < goal.targetAmount;
  const owner = usePeople().data?.find((p) => p.id === goal.personId);
  return (
    <Paper variant="outlined" component="section" sx={{ p: 2.5 }}>
      <Stack spacing={1.5} sx={{ height: "100%" }}>
        <Stack direction="row" sx={{ alignItems: "start", minHeight: 52 }}>
          <Box sx={{ mr: "auto" }}>
            <Typography variant="h6" component="h2">{goal.name}</Typography>
            {owner && <Typography variant="body2" color="text.secondary">Belongs to {owner.name}</Typography>}
          </Box>
          <Button size="small" onClick={() => setEditing(true)} aria-label={`Edit ${goal.name}`}>Edit</Button>
          {goal.frequency && goal.planned > 0 && <Button size="small" onClick={() => setPlanning(true)}>Plan</Button>}
        </Stack>
        <Typography component="p" sx={{ fontSize: "1.5rem", fontWeight: 700 }}>{formatRupees(goal.value)} <Gain value={goal.value} invested={goal.invested} /></Typography>
        {goal.targetAmount > 0 && (
          <Progress label={goal.targetDate ? `Target by ${formatDate(goal.targetDate)}` : "Target"} value={goal.value} target={goal.targetAmount} />
        )}
        {late && <Alert severity="warning" action={<Button color="inherit" size="small" onClick={() => setEditing(true)}>Change</Button>}>The target date has passed.</Alert>}
        {goal.frequency && (goal.planned > 0
          ? <Progress label={goal.frequency === "monthly" ? `Saved for ${formatMonth(goal.periodStart.slice(0, 7))}` : "Saved this financial year"} value={goal.saved} target={goal.planned} />
          : <Button size="small" variant="outlined" sx={{ alignSelf: "start" }} onClick={() => setPlanning(true)}>Set how much to save each {goal.frequency === "monthly" ? "month" : "year"}</Button>)}
        <List disablePadding sx={{ mx: -1 }}>
          {investments.map((i) => (
            <Stack key={i.id} direction="row" sx={{ alignItems: "center" }}>
            <ListItemButton component={Link} to={`/investments/${i.id}`} sx={{ px: 1 }}>
              <ListItemText primary={i.name} secondary={i.platform || undefined} />
              <Box sx={{ textAlign: "right" }}>
                <Typography sx={{ fontVariantNumeric: "tabular-nums" }}>{formatRupees(i.value)}</Typography>
                <Gain value={i.value} invested={i.invested} />
              </Box>
            </ListItemButton>
            <IconButton color="primary" aria-label={`Add money to ${i.name}`} title="Add money" onClick={() => setAdding(i)}><AddCircle /></IconButton>
            </Stack>
          ))}
        </List>
        <Button onClick={onAdd} aria-label={`Add investment to ${goal.name}`} sx={{ alignSelf: "start", mt: "auto !important" }}>Add investment</Button>
      </Stack>
      {editing && <GoalDialog goal={goal} onClose={() => setEditing(false)} />}
      {adding && <AddMoney investment={adding} onClose={() => setAdding(undefined)} />}
      {planning && <PlanDialog goal={goal} onClose={() => setPlanning(false)} />}
    </Paper>
  );
}

function GoalDialog({ goal, onClose }: { goal?: Goal; onClose: () => void }) {
  const [name, setName] = useState(goal?.name ?? "");
  const [owner, setOwner] = useState(String(goal?.personId ?? ""));
  const people = usePeople().data ?? [];
  const [target, setTarget] = useState(goal?.targetAmount ? String(goal.targetAmount) : "");
  const [targetDate, setTargetDate] = useState(goal?.targetDate ?? "");
  const [frequency, setFrequency] = useState<string>(goal?.frequency ?? "");
  const change = useChange(onClose);
  const save = () => change.mutate({
    method: goal ? "PUT" : "POST", path: goal ? `/goals/${goal.id}` : "/goals",
    body: { name, personId: Number(owner), targetAmount: toRupees(target), targetDate, frequency },
  });
  return (
    <FormDialog title={goal ? `Edit ${goal.name}` : "Add goal"} onClose={onClose} onSave={save} change={change}>
      <TextInput required autoFocus label="Name" value={name} onChange={setName} help="Such as Retirement or Kid's future" />
      <NameField label="Whose goal is it?" none="Mine" noun="person" path="/people" value={owner} onChange={setOwner} options={people} />
      {owner && <Typography variant="body2" color="text.secondary">Its investments will not count towards your worth.</Typography>}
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
  const [rate, setRate] = useState(investment?.expectedReturn ? String(investment.expectedReturn) : "");
  const [grows, setGrows] = useState(investment?.paysInterest ? "interest" : "value");
  const change = useChange(onClose);
  const send = (archived: boolean) => change.mutate({
    method: investment ? "PUT" : "POST", path: investment ? `/investments/${investment.id}` : "/investments",
    body: {
      name, platform, goalId: Number(goal), openingInvested: toRupees(invested), openingValue: toRupees(value || invested),
      expectedReturn: Number(rate), paysInterest: grows === "interest",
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
      <AmountInput label="Expected return (% a year)" value={rate} onChange={setRate} help="Used for estimates. Such as 7 for PPF, 8 for EPF, 10 for mutual funds and shares." />
      <SelectInput label="How it grows" value={grows} onChange={setGrows} options={[["value", "I update its value"], ["interest", "Interest is added, as with PPF"]]} />
      {investment && investment.value !== 0 && <Typography variant="body2" color="text.secondary">You can close it once it is worth zero.</Typography>}
    </FormDialog>
  );
}
