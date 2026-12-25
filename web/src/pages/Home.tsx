import { Alert, Box, Button, Paper, Skeleton, Stack, Typography } from "@mui/material";
import { Suspense, lazy } from "react";
import { Link, useSearchParams } from "react-router";
import { type EntryKind, type GoalOutlook, type MonthTotals, errorText, useEntries, useGoalInsights, usePending, useReport, useWorth } from "../api";
import { CategoryBars } from "../CategoryBars";
import { EntryList } from "../EntryList";
import { formatMonth, formatRupees, today } from "../format";
import { MonthPicker } from "../MonthPicker";
import { PlanStatus } from "../PlanStatus";
import { Pending } from "../Pending";
import { Reminders } from "../Reminders";
import { Progress } from "./Goals";

// The chart library is large, so the numbers appear before it loads.
const SpendingDonut = lazy(() => import("../SpendingDonut"));
const TrendChart = lazy(() => import("./TrendChart"));

const recentCount = 6;
const quickAdds: [EntryKind, string][] = [["expense", "Expense"], ["income", "Income"], ["transfer", "Transfer"], ["saving", "Saving"]];

export function Home({ onAdd }: { onAdd: (kind: EntryKind) => void }) {
  const [params, setParams] = useSearchParams();
  const month = params.get("month") ?? today().slice(0, 7);
  const report = useReport(month);
  const entries = useEntries(`month=${month}`);
  const pending = usePending().data ?? [];
  const goals = useGoalInsights().data ?? [];
  return (
    <Stack spacing={3}>
      <Stack direction="row" useFlexGap spacing={2} sx={{ alignItems: "center", flexWrap: "wrap" }}>
        <Box sx={{ mr: "auto" }}><MonthPicker month={month} onChange={(next) => setParams({ month: next }, { replace: true })} /></Box>
        <Stack direction="row" useFlexGap spacing={1} sx={{ flexWrap: "wrap" }} role="group" aria-label="Quick add">
          {quickAdds.map(([kind, label]) => <Button key={kind} variant="outlined" size="small" onClick={() => onAdd(kind)}>+ {label}</Button>)}
        </Stack>
      </Stack>
      <Reminders />
      {pending.length > 0 && <Pending items={pending} />}
      {report.error && <Alert severity="error">{errorText(report.error)}</Alert>}
      <Box sx={{ display: "grid", gap: 3, gridTemplateColumns: { xs: "minmax(0, 1fr)", md: "minmax(0, 7fr) minmax(0, 5fr)" }, alignItems: "start" }}>
        <Stack spacing={3}>
          {report.data ? <MonthSummary totals={report.data.totals} /> : <Skeleton variant="rounded" height={190} />}
          {report.data && (
            <Suspense fallback={<Skeleton variant="rounded" height={300} />}><TrendChart trend={report.data.trend} /></Suspense>
          )}
          <section>
            <SectionTitle title="Latest entries" link={`/entries?month=${month}`} action="All entries" />
            {entries.data && <EntryList entries={entries.data.slice(0, recentCount)} />}
          </section>
        </Stack>
        <Stack spacing={3}>
          <NetWorth />
          <section>
            <SectionTitle title="Where it went" link={`/insights?view=spending&month=${month}`} action="Compare" />
            {report.data && (
              <Stack spacing={2}>
                <Suspense fallback={<Skeleton variant="rounded" height={220} />}><SpendingDonut categories={report.data.categories} /></Suspense>
                <CategoryBars categories={report.data.categories} linkTo={(id) => `/entries?month=${month}&category=${id}`} />
              </Stack>
            )}
          </section>
          {goals.length > 0 && (
            <section>
              <SectionTitle title="Savings targets" link="/insights" action="Insights" />
              <Paper variant="outlined" sx={{ p: 2 }}>
                <Stack spacing={2.5}>{goals.map((g) => <GoalSummary key={g.goalId} outlook={g} />)}</Stack>
              </Paper>
            </section>
          )}
          <Button component={Link} to={`/reports?month=${month}`}>Report for {formatMonth(month)}</Button>
        </Stack>
      </Box>
    </Stack>
  );
}

/** This period's saving against the plan, or the overall target if there is no plan. */
function GoalSummary({ outlook: o }: { outlook: GoalOutlook }) {
  const current = o.periods.at(-1);
  return (
    <div>
      {current && current.planned > 0 && <Progress label={o.name} value={current.saved} target={current.planned} />}
      {!(current && current.planned > 0) && (o.targetAmount > 0
        ? <Progress label={o.name} value={o.value} target={o.targetAmount} />
        : <Typography variant="body2">{o.name}: {formatRupees(o.value)}</Typography>)}
      <PlanStatus outlook={o} />
    </div>
  );
}

function SectionTitle({ title, link, action }: { title: string; link?: string; action?: string }) {
  return (
    <Stack direction="row" sx={{ justifyContent: "space-between", alignItems: "center", minHeight: 40 }}>
      <Typography variant="h6" component="h2">{title}</Typography>
      {link && <Button size="small" component={Link} to={link}>{action}</Button>}
    </Stack>
  );
}

/** What is left this month, and how income was split. */
function MonthSummary({ totals }: { totals: MonthTotals }) {
  const share = (amount: number) => `${Math.max(0, Math.min(100, (amount / Math.max(1, totals.income)) * 100))}%`;
  const figures: [string, number, string][] = [
    ["Income", totals.income, "rgb(255 255 255 / 22%)"], ["Spent", totals.expense, "#ffb48a"], ["Saved", totals.saved, "#8fe3d2"],
  ];
  return (
    <Paper component="section" elevation={0} sx={{ p: { xs: 2.5, sm: 3 }, color: "#fff", background: "linear-gradient(135deg, #0b6b5d, #0a463f)" }}>
      <Typography sx={{ opacity: 0.85 }}>{totals.net < 0 ? "Over your income by" : "Left this month"}</Typography>
      <Typography sx={{ fontSize: { xs: "2.1rem", sm: "2.6rem" }, fontWeight: 750, letterSpacing: "-0.03em", lineHeight: 1.2 }}>{formatRupees(Math.abs(totals.net))}</Typography>
      <Box aria-hidden sx={{ display: "flex", gap: "2px", height: 10, my: 2, borderRadius: 5, overflow: "hidden", bgcolor: "rgb(255 255 255 / 22%)" }}>
        <Box sx={{ width: share(totals.expense), bgcolor: "#ffb48a" }} />
        <Box sx={{ width: share(totals.saved), bgcolor: "#8fe3d2" }} />
      </Box>
      <Box sx={{ display: "grid", gridTemplateColumns: "repeat(3, 1fr)", gap: 1 }}>
        {figures.map(([label, amount, color]) => (
          <div key={label}>
            <Typography variant="body2" sx={{ display: "flex", alignItems: "center", gap: 0.75, opacity: 0.9 }}>
              <Box component="span" sx={{ width: 10, height: 10, borderRadius: "3px", bgcolor: color }} />{label}
            </Typography>
            <Typography sx={{ fontWeight: 650, fontSize: { xs: "1rem", sm: "1.2rem" } }}>{formatRupees(amount)}</Typography>
          </div>
        ))}
      </Box>
    </Paper>
  );
}

function NetWorth() {
  const worth = useWorth().data;
  if (!worth) return <Skeleton variant="rounded" height={190} />;
  const parts: [string, number, string][] = [
    ["Bank, wallets and cash", worth.accounts, "/accounts"], ["Investments", worth.investments, "/investments"],
    ["People", worth.people, "/people"], ["Credit cards", worth.cards, "/accounts"], ["Loans", worth.loans, "/loans"],
  ];
  return (
    <Paper component="section" variant="outlined" sx={{ p: 2.5 }}>
      <Typography component="h2" color="text.secondary">Net worth</Typography>
      <Typography sx={{ fontSize: "1.7rem", fontWeight: 700, letterSpacing: "-0.02em" }}>{formatRupees(worth.total)}</Typography>
      <Stack spacing={0.75} sx={{ mt: 1.5 }}>
        {parts.filter(([, amount]) => amount !== 0).map(([label, amount, to]) => (
          <Stack key={label} direction="row" sx={{ justifyContent: "space-between" }}>
            <Typography variant="body2" component={Link} to={to} sx={{ color: "text.primary" }}>{label}</Typography>
            <Typography variant="body2" sx={{ fontVariantNumeric: "tabular-nums" }}>{formatRupees(amount)}</Typography>
          </Stack>
        ))}
      </Stack>
      {worth.others !== 0 && (
        <Typography variant="body2" color="text.secondary" sx={{ mt: 1.5 }}>Not counted: {formatRupees(worth.others)} in other people&rsquo;s goals.</Typography>
      )}
    </Paper>
  );
}
