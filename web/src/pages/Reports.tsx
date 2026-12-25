import { Box, Button, Paper, Skeleton, Stack, Table, TableBody, TableCell, TableHead, TableRow, ToggleButton, ToggleButtonGroup, Typography } from "@mui/material";
import { type ReactNode, Suspense, lazy } from "react";
import { useSearchParams } from "react-router";
import { type CategoryTotal, type MonthTotals, useGoalInsights, useReport, useYearReport } from "../api";
import { divisions } from "../categories";
import { formatDate, formatMonth, formatRupees, today } from "../format";
import { MonthPicker, YearPicker } from "../MonthPicker";

const SpendingDonut = lazy(() => import("../SpendingDonut"));
const TrendChart = lazy(() => import("./TrendChart"));

type Totals = Omit<MonthTotals, "month">;

export function Reports() {
  const [params, setParams] = useSearchParams();
  const month = params.get("month") ?? today().slice(0, 7);
  const year = Number(params.get("year"));
  const go = (next: Record<string, string>) => setParams(next, { replace: true });
  const csv = year ? [`${year}-01`, `${year}-12`, year] : [month, month, month];
  return (
    <Stack spacing={3}>
      <Stack direction="row" useFlexGap spacing={2} sx={{ alignItems: "center", flexWrap: "wrap", displayPrint: "none" }}>
        <ToggleButtonGroup exclusive size="small" color="primary" value={year ? "year" : "month"} aria-label="Kind of report"
          onChange={(_, kind: string | null) => { if (kind) go(kind === "year" ? { year: month.slice(0, 4) } : { month: year ? `${year}-12` : month }); }}>
          <ToggleButton value="month">Monthly</ToggleButton><ToggleButton value="year">Yearly</ToggleButton>
        </ToggleButtonGroup>
        <Button variant="contained" sx={{ ml: "auto" }} onClick={() => print()}>Print or save as PDF</Button>
        <Button component="a" href={`/api/export?from=${csv[0]}&to=${csv[1]}`} download={`budget-${csv[2]}.csv`}>Download CSV</Button>
      </Stack>
      {year ? <YearPicker year={year} onChange={(next) => go({ year: String(next) })} /> : <MonthPicker month={month} onChange={(next) => go({ month: next })} />}
      {year ? <Yearly year={year} /> : <Monthly month={month} />}
      <GoalTable />
    </Stack>
  );
}

function Monthly({ month }: { month: string }) {
  const report = useReport(month).data;
  if (!report) return <Skeleton variant="rounded" height={400} />;
  return (
    <>
      <Summary totals={report.totals} />
      <Spending categories={report.categories} />
      <Suspense fallback={<Skeleton variant="rounded" height={300} />}><TrendChart trend={report.trend} /></Suspense>
    </>
  );
}

function Yearly({ year }: { year: number }) {
  const report = useYearReport(year).data;
  if (!report) return <Skeleton variant="rounded" height={400} />;
  return (
    <>
      <Summary totals={report} />
      <Spending categories={report.categories} />
      <Suspense fallback={<Skeleton variant="rounded" height={300} />}><TrendChart trend={report.months} title={`Months of ${year}`} /></Suspense>
      <Section title="Month by month">
        <Rows head={["Month", "Income", "Spent", "Saved", "Left"]}
          rows={report.months.map((m) => [formatMonth(m.month), m.income, m.expense, m.saved, m.net])} />
      </Section>
    </>
  );
}

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <Box component="section" sx={{ breakInside: "avoid" }}>
      <Typography variant="h6" component="h2" gutterBottom>{title}</Typography>
      {children}
    </Box>
  );
}

function Summary({ totals }: { totals: Totals }) {
  const figures: [string, number][] = [["Income", totals.income], ["Spent", totals.expense], ["Saved", totals.saved], ["Left", totals.net]];
  return (
    <Paper variant="outlined" sx={{ p: 2.5, display: "grid", gap: 2, gridTemplateColumns: { xs: "1fr 1fr", sm: "repeat(4, 1fr)" } }}>
      {figures.map(([label, amount]) => (
        <div key={label}>
          <Typography variant="body2" color="text.secondary">{label}</Typography>
          <Typography sx={{ fontSize: "1.3rem", fontWeight: 700 }}>{formatRupees(amount)}</Typography>
        </div>
      ))}
    </Paper>
  );
}

function Spending({ categories }: { categories: CategoryTotal[] }) {
  if (categories.length === 0) return <Typography color="text.secondary">Nothing spent.</Typography>;
  return (
    <Section title="Spending by category">
      <Box sx={{ display: "grid", gap: 2, gridTemplateColumns: { xs: "minmax(0, 1fr)", sm: "repeat(2, minmax(0, 1fr))" }, alignItems: "start" }}>
        <Suspense fallback={<Skeleton variant="rounded" height={220} />}><SpendingDonut categories={categories} /></Suspense>
        <Rows head={["Category", "Spent"]} rows={categories.flatMap((c) => [[c.name, c.amount], ...divisions(c).map((part) => [`– ${part.name}`, part.amount])])} />
      </Box>
    </Section>
  );
}

function GoalTable() {
  const goals = useGoalInsights().data ?? [];
  if (goals.length === 0) return null;
  return (
    <Section title={`Goals on ${formatDate(today())}`}>
      <Rows head={["Goal", "Worth", "Target", "Behind plan"]}
        rows={goals.map((g) => [g.name, g.value, g.targetAmount || "None", g.periods.length > 0 ? Math.max(0, g.behind) : "No plan"])} />
    </Section>
  );
}

function Rows({ head, rows }: { head: string[]; rows: (string | number)[][] }) {
  return (
    <Paper variant="outlined" sx={{ overflowX: "auto" }}>
      <Table size="small">
        <TableHead><TableRow>{head.map((h, i) => <TableCell key={h} align={i > 0 ? "right" : "left"}>{h}</TableCell>)}</TableRow></TableHead>
        <TableBody>
          {rows.map((row) => (
            <TableRow key={row[0]}>{row.map((cell, i) => <TableCell key={head[i]} align={i > 0 ? "right" : "left"}>{typeof cell === "number" ? formatRupees(cell) : cell}</TableCell>)}</TableRow>
          ))}
        </TableBody>
      </Table>
    </Paper>
  );
}
