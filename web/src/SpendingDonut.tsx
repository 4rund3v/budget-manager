import ArrowBack from "@mui/icons-material/ArrowBack";
import ChevronRight from "@mui/icons-material/ChevronRight";
import { Box, Button, ButtonBase, Paper, Stack, Typography } from "@mui/material";
import { PieChart } from "@mui/x-charts/PieChart";
import { useState } from "react";
import type { CategoryTotal } from "./api";
import { divisions } from "./categories";
import { useChartColors } from "./colors";
import { formatRupees } from "./format";

const size = 190;

/** The share of each category: the largest five, and the rest together. One with parts opens to show them. */
export default function SpendingDonut({ categories }: { categories: CategoryTotal[] }) {
  const colors = useChartColors();
  const [openId, setOpenId] = useState<number>();
  const open = categories.find((c) => c.categoryId === openId && divisions(c).length > 0);
  // Cashback can make a category negative, and a slice cannot be.
  const spent = (open ? divisions(open) : categories).filter((c) => c.amount > 0);
  const total = spent.reduce((sum, c) => sum + c.amount, 0);
  if (total === 0) return null;
  const shown = spent.length > colors.series.length + 1 ? colors.series.length : spent.length;
  const rest = spent.slice(shown).reduce((sum, c) => sum + c.amount, 0);
  const slices = spent.slice(0, shown).map((c, i) => ({
    id: c.categoryId, label: c.name, value: c.amount, color: colors.series[i] ?? colors.other, opens: !open && divisions(c).length > 0,
  }));
  if (rest > 0) slices.push({ id: -1, label: "Other", value: rest, color: colors.other, opens: false });
  const percent = (value: number) => `${((value / total) * 100).toFixed(0)}%`;
  return (
    <Paper variant="outlined" sx={{ p: 2 }}>
      {open && <Button size="small" startIcon={<ArrowBack />} onClick={() => setOpenId(undefined)}>All categories</Button>}
      <Box sx={{ display: "flex", flexWrap: "wrap", alignItems: "center", justifyContent: "center", gap: 2 }}>
        <Box sx={{ position: "relative", width: size, height: size }}>
          <PieChart hideLegend width={size} height={size} margin={0}
            onItemClick={(_, { dataIndex }) => { const slice = slices[dataIndex]; if (slice?.opens) setOpenId(slice.id); }}
            series={[{ data: slices, innerRadius: "64%", paddingAngle: 1.5, cornerRadius: 3, valueFormatter: ({ value }) => `${formatRupees(value)}, ${percent(value)}` }]} />
          <Box sx={{ position: "absolute", inset: 0, display: "grid", placeContent: "center", textAlign: "center", pointerEvents: "none" }}>
            <Typography variant="body2" color="text.secondary">{open?.name ?? "Spent"}</Typography>
            <Typography sx={{ fontWeight: 700 }}>{formatRupees(total)}</Typography>
          </Box>
        </Box>
        <Stack component="ul" spacing={0.75} sx={{ flex: "1 1 150px", m: 0, p: 0, listStyle: "none" }}>
          {slices.map((s) => (
            <Stack component="li" key={s.id} direction="row" spacing={1} sx={{ alignItems: "center" }}>
              <Box sx={{ width: 12, height: 12, borderRadius: "3px", bgcolor: s.color, flexShrink: 0, printColorAdjust: "exact" }} />
              {s.opens ? (
                <Box sx={{ flex: 1 }}>
                  <ButtonBase title={`Show what is in ${s.label}`} onClick={() => setOpenId(s.id)} sx={{ typography: "body2", borderRadius: 1, textAlign: "left" }}>
                    {s.label}<ChevronRight fontSize="small" sx={{ color: "text.secondary", displayPrint: "none" }} />
                  </ButtonBase>
                </Box>
              ) : <Typography variant="body2" sx={{ flex: 1 }}>{s.label}</Typography>}
              <Typography variant="body2" sx={{ fontVariantNumeric: "tabular-nums" }}>{percent(s.value)}</Typography>
            </Stack>
          ))}
        </Stack>
      </Box>
    </Paper>
  );
}
