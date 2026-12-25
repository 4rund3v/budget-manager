import {
  Box, Button, Paper, Stack, Table, TableBody, TableCell, TableHead, TableRow, Typography,
} from "@mui/material";
import { BarChart } from "@mui/x-charts/BarChart";
import { useState } from "react";
import type { MonthTotals } from "../api";
import { useChartColors } from "../colors";
import { formatCompact, formatMonth, formatMonthShort, formatRupees } from "../format";

export default function TrendChart({ trend, title = "Last 12 months" }: { trend: MonthTotals[]; title?: string }) {
  const [asTable, setAsTable] = useState(false);
  const { series } = useChartColors();
  const value = (amount: number | null) => formatRupees(amount ?? 0);
  return (
    <Box component="section" sx={{ breakInside: "avoid" }}>
      <Stack direction="row" sx={{ justifyContent: "space-between", alignItems: "center" }}>
        <Typography variant="h6" component="h2">{title}</Typography>
        <Button size="small" sx={{ displayPrint: "none" }} onClick={() => setAsTable(!asTable)}>{asTable ? "Show chart" : "Show table"}</Button>
      </Stack>
      <Paper variant="outlined" sx={{ p: 1, overflowX: "auto" }}>
        {asTable ? (
          <Table size="small">
            <TableHead>
              <TableRow><TableCell>Month</TableCell><TableCell align="right">Income</TableCell><TableCell align="right">Spent</TableCell><TableCell align="right">Saved</TableCell></TableRow>
            </TableHead>
            <TableBody>
              {trend.toReversed().map((t) => (
                <TableRow key={t.month}>
                  <TableCell>{formatMonth(t.month)}</TableCell>
                  <TableCell align="right">{formatRupees(t.income)}</TableCell>
                  <TableCell align="right">{formatRupees(t.expense)}</TableCell>
                  <TableCell align="right">{formatRupees(t.saved)}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        ) : (
          <BarChart height={260} borderRadius={4} grid={{ horizontal: true }} margin={{ left: 0, right: 8 }}
            colors={series}
            xAxis={[{ scaleType: "band", data: trend.map((t) => formatMonthShort(t.month)), categoryGapRatio: 0.3, barGapRatio: 0.1 }]}
            yAxis={[{ width: 44, valueFormatter: formatCompact }]}
            series={[
              { label: "Income", data: trend.map((t) => t.income), valueFormatter: value },
              { label: "Spent", data: trend.map((t) => t.expense), valueFormatter: value },
              { label: "Saved", data: trend.map((t) => t.saved), valueFormatter: value },
            ]} />
        )}
      </Paper>
    </Box>
  );
}
