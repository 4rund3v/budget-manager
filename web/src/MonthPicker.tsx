import ChevronLeft from "@mui/icons-material/ChevronLeft";
import ChevronRight from "@mui/icons-material/ChevronRight";
import { IconButton, Stack, Typography } from "@mui/material";
import { formatMonth, shiftMonth } from "./format";

export function MonthPicker({ month, onChange }: { month: string; onChange: (month: string) => void }) {
  return (
    <Stack direction="row" spacing={0.5} sx={{ alignItems: "center" }}>
      <IconButton aria-label="Previous month" edge="start" onClick={() => onChange(shiftMonth(month, -1))}><ChevronLeft /></IconButton>
      <Typography variant="h5" component="h1" sx={{ minWidth: { sm: 200 }, textAlign: "center" }}>{formatMonth(month)}</Typography>
      <IconButton aria-label="Next month" onClick={() => onChange(shiftMonth(month, 1))}><ChevronRight /></IconButton>
    </Stack>
  );
}
