import { BarChart } from "@mui/x-charts/BarChart";
import { LineChart } from "@mui/x-charts/LineChart";
import type { GoalOutlook, MonthSpending } from "../api";
import { useChartColors } from "../colors";
import { formatCompact, formatDate, formatMonthShort, formatRupees } from "../format";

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

/** What a goal was worth, where it is heading and the path it needs. */
export function PathChart({ outlook }: { outlook: GoalOutlook }) {
  const { series } = useChartColors();
  const dates = [...new Set([...outlook.history, ...outlook.path].map((p) => p.date))].sort();
  const history = new Map(outlook.history.map((h) => [h.date, h.amount]));
  const path = new Map(outlook.path.map((p) => [p.date, p]));
  const day = (d: Date) => formatDate(`${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`);
  return (
    <LineChart {...shared} height={280} colors={[series[0] ?? "", series[1] ?? "", series[2] ?? ""]}
      xAxis={[{ scaleType: "time", data: dates.map((d) => new Date(`${d}T00:00:00`)), tickNumber: 5,
        valueFormatter: (d: Date, { location }) => (location === "tick" ? String(d.getFullYear()) : day(d)) }]}
      series={[
        { label: "Worth", data: dates.map((d) => history.get(d) ?? null), valueFormatter: money, showMark: false, connectNulls: true, curve: "linear" },
        { label: "Expected at your pace", data: dates.map((d) => path.get(d)?.expected ?? null), valueFormatter: money, showMark: false, connectNulls: true },
        { label: "Needed for the target", data: dates.map((d) => path.get(d)?.needed ?? null), valueFormatter: money, showMark: false, connectNulls: true },
      ]} />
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
