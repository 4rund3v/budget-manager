import { Alert, Box, Button, Link as TextLink, Paper, Skeleton, Stack, Tab, Table, TableBody, TableCell, TableHead, TableRow, Tabs, ToggleButton, ToggleButtonGroup, Typography } from "@mui/material";
import { type ReactNode, Suspense, lazy, useState } from "react";
import { Link, useSearchParams } from "react-router";
import { type CategoryChange, type GoalOutlook, type SpendingInsights, useGoalInsights, useSpendingInsights } from "../api";
import { divisions } from "../categories";
import { formatMonth, formatRupees, formatShort, today } from "../format";
import { MonthPicker } from "../MonthPicker";
import { missedPeriods } from "../outlook";
import { PlanStatus } from "../PlanStatus";
import type { Range } from "./InsightCharts";

const PlanChart = lazy(() => import("./InsightCharts").then((m) => ({ default: m.PlanChart })));
const PathChart = lazy(() => import("./InsightCharts").then((m) => ({ default: m.PathChart })));
const FixedChart = lazy(() => import("./InsightCharts").then((m) => ({ default: m.FixedChart })));

export function Insights() {
  const [params, setParams] = useSearchParams();
  const view = params.get("view") === "spending" ? "spending" : "goals";
  const month = params.get("month") ?? today().slice(0, 7);
  return (
    <Stack spacing={3}>
      <Typography variant="h5" component="h1">Insights</Typography>
      <Tabs value={view} onChange={(_, next: string) => setParams({ view: next }, { replace: true })}>
        <Tab value="goals" label="Savings and goals" />
        <Tab value="spending" label="Spending" />
      </Tabs>
      {view === "goals" ? <GoalInsights /> : (
        <>
          <MonthPicker month={month} onChange={(next) => setParams({ view, month: next }, { replace: true })} />
          <Spending month={month} />
        </>
      )}
    </Stack>
  );
}

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <Paper component="section" variant="outlined" sx={{ p: { xs: 2, md: 2.5 }, minWidth: 0 }}>
      <Typography variant="h6" component="h2" gutterBottom>{title}</Typography>
      {children}
    </Paper>
  );
}

const Chart = ({ children }: { children: ReactNode }) => <Suspense fallback={<Skeleton variant="rounded" height={220} />}>{children}</Suspense>;

function GoalInsights() {
  const outlooks = useGoalInsights().data;
  if (!outlooks) return <Skeleton variant="rounded" height={300} />;
  if (outlooks.length === 0) return <Typography>Add a <TextLink component={Link} to="/goals">goal</TextLink> to see how your savings are doing.</Typography>;
  return outlooks.map((o) => (
    <Section key={o.goalId} title={o.name}>
      <Box sx={{ display: "grid", gap: 3, gridTemplateColumns: { xs: "minmax(0, 1fr)", md: "minmax(0, 2fr) minmax(0, 3fr)" } }}>
        <div>
          <Typography component="h3" sx={{ fontWeight: 600 }}>Saved against your plan</Typography>
          <PlanStatus outlook={o} />
          {o.behind > 0 && <MakeUp outlook={o} />}
          {o.periods.length > 1 && <Chart><PlanChart outlook={o} /></Chart>}
        </div>
        <div>
          <Typography component="h3" sx={{ fontWeight: 600 }}>On the way to {o.targetAmount > 0 ? `₹${formatShort(o.targetAmount)}` : "your target"}</Typography>
          <Heading outlook={o} />
          {o.path.length > 0 && <Growth outlook={o} />}
        </div>
      </Box>
      {o.path.length > 0 && o.parts.length > 0 && <Parts outlook={o} />}
    </Section>
  ));
}

function Growth({ outlook }: { outlook: GoalOutlook }) {
  const [range, setRange] = useState<Range>("target");
  return (
    <>
      <ToggleButtonGroup exclusive size="small" value={range} onChange={(_, next: Range | null) => { if (next) setRange(next); }} aria-label="Time shown" sx={{ my: 1 }}>
        <ToggleButton value="target">To the target</ToggleButton>
        <ToggleButton value="near">Last and next 12 months</ToggleButton>
      </ToggleButtonGroup>
      <Chart><PathChart outlook={outlook} range={range} /></Chart>
    </>
  );
}

/** Which saving was missed, and what puts the goal back on plan. */
function MakeUp({ outlook: o }: { outlook: GoalOutlook }) {
  const name = (startsOn: string) => (o.frequency === "yearly" ? `${startsOn.slice(0, 4)}-${String(Number(startsOn.slice(0, 4)) + 1).slice(2)}` : formatMonth(startsOn.slice(0, 7)));
  const missed = missedPeriods(o);
  // Extra saved in other periods, or misses from before the ones listed.
  const others = o.behind - missed.reduce((sum, p) => sum + p.planned - p.saved, 0);
  const { now, monthly, months, cost } = o.makeUp;
  return (
    <Box sx={{ my: 1.5 }}>
      <Alert severity="warning">
        To get back on plan, add <strong>{formatRupees(now)}</strong> now
        {months > 1 && <>, or <strong>{formatRupees(monthly)} extra a month</strong> for {months} months</>}. This includes the growth you missed.
        {cost > 0 && o.targetDate && ` If you don't, expect about ₹${formatShort(cost)} less by ${formatMonth(o.targetDate.slice(0, 7))}.`}
      </Alert>
      <Table size="small" sx={{ mt: 1 }}>
        <TableHead><TableRow><TableCell>Saved less than planned</TableCell><TableCell align="right">Saved</TableCell><TableCell align="right">Short by</TableCell></TableRow></TableHead>
        <TableBody>
          {missed.map((p) => (
            <TableRow key={p.startsOn}>
              <TableCell>{name(p.startsOn)}</TableCell><TableCell align="right">{formatRupees(p.saved)}</TableCell><TableCell align="right">{formatRupees(p.planned - p.saved)}</TableCell>
            </TableRow>
          ))}
          {others !== 0 && <TableRow><TableCell colSpan={2}>{others < 0 ? "Less the extra saved at other times" : "Before that"}</TableCell><TableCell align="right">{others < 0 && "−"}{formatRupees(Math.abs(others))}</TableCell></TableRow>}
          <TableRow><TableCell colSpan={2} sx={{ fontWeight: 650 }}>Behind plan</TableCell><TableCell align="right" sx={{ fontWeight: 650 }}>{formatRupees(o.behind)}</TableCell></TableRow>
        </TableBody>
      </Table>
    </Box>
  );
}

/** What each investment is expected to bring by the target date. */
function Parts({ outlook: o }: { outlook: GoalOutlook }) {
  return (
    <Box sx={{ overflowX: "auto", mt: 2 }}>
      <Typography component="h3" sx={{ fontWeight: 600 }}>Expected from each investment</Typography>
      <Table size="small">
        <TableHead>
          <TableRow>
            <TableCell>Investment</TableCell><TableCell align="right">Return</TableCell><TableCell align="right">Worth now</TableCell>
            <TableCell align="right">Added a month</TableCell><TableCell align="right">Growth</TableCell><TableCell align="right">By {formatMonth(o.targetDate?.slice(0, 7) ?? "")}</TableCell>
          </TableRow>
        </TableHead>
        <TableBody>
          {o.parts.map((p) => (
            <TableRow key={p.investmentId}>
              <TableCell><TextLink component={Link} to={`/investments/${p.investmentId}`} color="inherit">{p.name}</TextLink></TableCell>
              <TableCell align="right">{p.expectedReturn > 0 ? `${p.expectedReturn}%` : "Not set"}</TableCell>
              {[p.value, p.monthly, p.growth, p.expected].map((amount, n) => <TableCell key={n} align="right">₹{formatShort(amount)}</TableCell>)}
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </Box>
  );
}

/** Where a goal is heading, in words. */
function Heading({ outlook: o }: { outlook: GoalOutlook }) {
  const edit = <Button size="small" color="inherit" component={Link} to="/goals">Goals</Button>;
  if (o.targetAmount === 0 || !o.targetDate) return <Alert severity="info" action={edit}>Give this goal a target amount and date to see where it is heading.</Alert>;
  if (o.path.length === 0) return <Alert severity="warning" action={edit}>The target date has passed. Set a new one to see where this goal is heading.</Alert>;
  const missing = o.parts.filter((p) => p.expectedReturn === 0).map((p) => p.name);
  const planned = o.plan.at(-1)?.amount;
  const by = formatMonth(o.targetDate.slice(0, 7));
  const pace = o.paceIsPlan ? `If you save ₹${formatShort(o.pace)} a month as planned` : `At your pace of ₹${formatShort(o.pace)} a month`;
  return (
    <>
      <Typography variant="body2">
        {pace}, you would have about <strong>₹{formatShort(o.expected)}</strong> by {by}
        {o.short > 0 ? <>, <strong>₹{formatShort(o.short)} short</strong>. Saving about <strong>₹{formatShort(o.needed)} a month</strong> would reach the target.</> : ", which reaches the target."}
      </Typography>
      {planned !== undefined && !o.paceIsPlan && (
        <Typography variant="body2">
          Always following your plan would bring about <strong>₹{formatShort(planned)}</strong>{planned < o.targetAmount ? `, so the plan itself is ₹${formatShort(o.targetAmount - planned)} short.` : "."}
        </Typography>
      )}
      <Typography variant="body2" color="text.secondary">
        An estimate that compounds each investment at the yearly return you set on it. Real returns vary.{missing.length > 0 && ` No growth is assumed for ${missing.join(", ")}.`}
      </Typography>
    </>
  );
}

function Spending({ month }: { month: string }) {
  const insights = useSpendingInsights(month).data;
  if (!insights) return <Skeleton variant="rounded" height={300} />;
  return (
    <>
      {insights.unfinished && <Alert severity="info">{formatMonth(month)} is not over, so its amounts will still grow.</Alert>}
      <Highlights insights={insights} />
      <Section title="Compared with earlier months">
        {insights.categories.length === 0 ? <Typography color="text.secondary">Nothing spent in these months.</Typography> : <Comparison categories={insights.categories} month={month} />}
      </Section>
      <Section title="Fixed and other spending">
        <Typography variant="body2" color="text.secondary">Fixed spending comes from your recurring items, such as rent and insurance.</Typography>
        <Chart><FixedChart months={insights.months} /></Chart>
      </Section>
    </>
  );
}

function Highlights({ insights }: { insights: SpendingInsights }) {
  const current = insights.months.at(-1);
  if (!current) return null;
  const rises = insights.categories.filter((c) => c.average > 0 && c.amount > c.average).sort((a, b) => (b.amount - b.average) - (a.amount - a.average));
  const top = rises[0];
  const share = (amount: number) => (current.income > 0 ? `${((amount / current.income) * 100).toFixed(0)}% of income` : "No income recorded");
  const facts: [string, string, string][] = [
    ["Spent", formatRupees(current.expense), share(current.expense)],
    ["Saved", formatRupees(current.saved), share(current.saved)],
    ["Fixed spending", formatRupees(current.fixed), share(current.fixed)],
    top ? ["Biggest rise", top.name, `${formatRupees(top.amount - top.average)} above average`] : ["Biggest rise", "None", "No category is above its average"],
  ];
  return (
    <Box sx={{ display: "grid", gap: 2, gridTemplateColumns: { xs: "repeat(2, minmax(0, 1fr))", md: "repeat(4, minmax(0, 1fr))" } }}>
      {facts.map(([label, value, note]) => (
        <Paper key={label} variant="outlined" sx={{ p: 2 }}>
          <Typography variant="body2" color="text.secondary">{label}</Typography>
          <Typography sx={{ fontSize: "1.25rem", fontWeight: 700 }}>{value}</Typography>
          <Typography variant="body2" color="text.secondary">{note}</Typography>
        </Paper>
      ))}
    </Box>
  );
}

function Comparison({ categories, month }: { categories: CategoryChange[]; month: string }) {
  const change = (c: CategoryChange) => {
    const difference = c.amount - c.average;
    if (c.average === 0) return "New";
    if (difference === 0) return "Same";
    return `${formatRupees(Math.abs(difference))} ${difference > 0 ? "more" : "less"}`;
  };
  return (
    <Box sx={{ overflowX: "auto" }}>
      <Table size="small">
        <TableHead>
          <TableRow>
            <TableCell>Category</TableCell><TableCell align="right">This month</TableCell><TableCell align="right">Month before</TableCell>
            <TableCell align="right">Average before</TableCell><TableCell align="right">Against average</TableCell>
          </TableRow>
        </TableHead>
        <TableBody>
          {categories.flatMap((c) => [{ ...c, part: false }, ...divisions(c).map((part) => ({ ...part, part: true }))]).map((c) => (
            <TableRow key={`${c.categoryId}/${String(c.part)}`}>
              <TableCell sx={{ pl: c.part ? 5 : 2 }}>{c.categoryId === 0 ? c.name : <Box component={Link} to={`/entries?month=${month}&category=${c.categoryId}`} sx={{ color: "inherit" }}>{c.name}</Box>}</TableCell>
              <TableCell align="right">{formatRupees(c.amount)}</TableCell>
              <TableCell align="right">{formatRupees(c.previous)}</TableCell>
              <TableCell align="right">{formatRupees(c.average)}</TableCell>
              <TableCell align="right" sx={{ whiteSpace: "nowrap", fontWeight: c.average > 0 && c.amount > c.average ? 650 : 400 }}>{change(c)}</TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
      <Typography variant="body2" color="text.secondary" sx={{ mt: 1 }}>The average is over up to three earlier months that have spending recorded.</Typography>
    </Box>
  );
}
