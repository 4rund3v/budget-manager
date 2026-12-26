import { BarChart } from "@mui/x-charts/BarChart";
import { ChartsReferenceLine } from "@mui/x-charts/ChartsReferenceLine";
import { LineChart } from "@mui/x-charts/LineChart";
import type { GoalOutlook, MonthSpending } from "../api";
import { useChartColors } from "../colors";
import { formatCompact, formatDate, formatMonthShort, formatRupees, formatShort } from "../format";
import { missedPeriods } from "../outlook";

const money = (amount: number | null) => (amount === null ? "" : formatRupees(amount));
const axis = [{ width: 50, valueFormatter: formatCompact }];
const shared = { grid: { horizontal: true }, margin: { left: 0, right: 16 }, yAxis: axis };

/** Planned and saved amounts for each period of a goal's plan. */
export function PlanChart({ outlook }: { outlook: GoalOutlook }) {
  const { series, other } = useChartColors();
  const label = (startsOn: string) => {
    const year = Number(startsOn.slice(0, 4));
    return outlook.frequency === "yearly" ? `${year}-${String(year + 1).slice(2)}` : formatMonthShort(startsOn.slice(0, 7));
  };
  return (
    <BarChart {...shared} height={220} borderRadius={4} colors={[other, series[2] ?? ""]}
      xAxis={[{ scaleType: "band", data: outlook.periods.map((p) => label(p.startsOn)), categoryGapRatio: 0.4, barGapRatio: 0.1 }]}
      series={[
        { label: "Planned", data: outlook.periods.map((p) => p.planned), valueFormatter: money },
        { label: "Saved", data: outlook.periods.map((p) => p.saved), valueFormatter: money },
      ]} />
  );
}

export type Range = "near" | "target";

const localDay = (d: Date) => `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`;
const yearFrom = (date: string, years: number) => String(Number(date.slice(0, 4)) + years) + date.slice(4);

/** What a goal was worth, against its plan, and where it is heading. */
export function PathChart({ outlook: o, range }: { outlook: GoalOutlook; range: Range }) {
  const { series, other } = useChartColors();
  const near = range === "near";
  const now = o.path[0]?.date ?? "";
  const [from, until] = near ? [yearFrom(now, -1), yearFrom(now, 1)] : ["", "9999"];
  const dates = [...new Set([...o.history, ...o.plan, ...o.path].map((p) => p.date))].filter((d) => d >= from && d <= until).sort();
  const history = new Map(o.history.map((h) => [h.date, h.amount]));
  const plan = new Map(o.plan.map((p) => [p.date, p.amount]));
  const path = new Map(o.path.map((p) => [p.date, p]));
  const short = new Map(missedPeriods(o).map((p) => [p.endsOn, p.planned - p.saved]));
  const line = { showMark: false, connectNulls: true, curve: "linear" as const, valueFormatter: money };
  return (
    <LineChart {...shared} height={320}
      sx={{ "& [data-series=pace], & [data-series=needed]": { strokeDasharray: "6 5" } }}
      xAxis={[{ scaleType: "time", data: dates.map((d) => new Date(`${d}T00:00:00`)), tickNumber: 5,
        valueFormatter: (d: Date, { location }) => (location !== "tick" ? formatDate(localDay(d)) : near ? formatMonthShort(localDay(d).slice(0, 7)) : String(d.getFullYear())) }]}
      series={[
        ...(o.plan.length > 0 ? [{ ...line, id: "plan", label: "Your plan", color: other, data: dates.map((d) => plan.get(d) ?? null) }] : []),
        // Before any month has finished the pace is the plan, so it would be the same line twice.
        ...(o.paceIsPlan && o.plan.length > 0 ? [] : [{ ...line, id: "pace", label: "At your pace", color: series[1] ?? "", data: dates.map((d) => path.get(d)?.expected ?? null) }]),
        // It is usually so much steeper that it would hide the small gaps of a single year.
        ...(near ? [] : [{ ...line, id: "needed", label: "Needed for the target", color: series[2] ?? "", data: dates.map((d) => path.get(d)?.needed ?? null) }]),
        { ...line, id: "worth", label: "Worth", color: series[0] ?? "", data: dates.map((d) => history.get(d) ?? null) },
        ...(near && short.size > 0 ? [{
          id: "missed", label: "Saved less than planned", color: series[3] ?? "", showMark: true, shape: "circle" as const, curve: "linear" as const,
          data: dates.map((d) => (short.has(d) ? history.get(d) ?? null : null)),
          valueFormatter: (_: number | null, { dataIndex }: { dataIndex: number }) => { const amount = short.get(dates[dataIndex] ?? ""); return amount ? `${formatRupees(amount)} short` : ""; },
        }] : []),
      ]}>
      {!near && <ChartsReferenceLine y={o.targetAmount} label={`Target ₹${formatShort(o.targetAmount)}`} labelAlign="start" labelStyle={{ fontSize: 12 }} lineStyle={{ strokeDasharray: "2 4" }} />}
    </LineChart>
  );
}

/** Fixed and variable spending, month by month. */
export function FixedChart({ months }: { months: MonthSpending[] }) {
  const { series } = useChartColors();
  return (
    <BarChart {...shared} height={240} borderRadius={4} colors={[series[0] ?? "", series[1] ?? ""]}
      xAxis={[{ scaleType: "band", data: months.map((m) => formatMonthShort(m.month)), categoryGapRatio: 0.45 }]}
      series={[
        { label: "Fixed", stack: "spent", data: months.map((m) => m.fixed), valueFormatter: money },
        { label: "Everything else", stack: "spent", data: months.map((m) => m.variable), valueFormatter: money },
      ]} />
  );
}
