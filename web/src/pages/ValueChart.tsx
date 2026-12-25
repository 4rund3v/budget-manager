import { LineChart } from "@mui/x-charts/LineChart";
import type { Growth } from "../api";
import { useChartColors } from "../colors";
import { formatCompact, formatDate, formatRupees } from "../format";

export default function ValueChart({ growth }: { growth: Growth[] }) {
  const { series } = useChartColors();
  return (
    <LineChart height={220} hideLegend grid={{ horizontal: true }} margin={{ left: 0, right: 16 }} colors={series}
      xAxis={[{ scaleType: "time", data: growth.map((g) => new Date(`${g.date}T00:00:00`)), valueFormatter: (d: Date) => formatDate(`${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}-${String(d.getDate()).padStart(2, "0")}`), tickNumber: 3 }]}
      yAxis={[{ width: 50, valueFormatter: formatCompact }]}
      series={[{ label: "Worth", data: growth.map((g) => g.value), valueFormatter: (v) => formatRupees(v ?? 0) }]} />
  );
}
