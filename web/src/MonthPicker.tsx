import ChevronLeft from "@mui/icons-material/ChevronLeft";
import ChevronRight from "@mui/icons-material/ChevronRight";
import { IconButton, Stack, Typography } from "@mui/material";
import { formatMonth, shiftMonth } from "./format";

interface PickerProps {
  text: string;
  unit: string;
  onMove: (by: number) => void;
}

function Picker({ text, unit, onMove }: PickerProps) {
  return (
    <Stack direction="row" spacing={0.5} sx={{ alignItems: "center" }}>
      <IconButton aria-label={`Previous ${unit}`} edge="start" sx={{ displayPrint: "none" }} onClick={() => onMove(-1)}><ChevronLeft /></IconButton>
      <Typography variant="h5" component="h1" sx={{ minWidth: { sm: 200 }, textAlign: "center" }}>{text}</Typography>
      <IconButton aria-label={`Next ${unit}`} sx={{ displayPrint: "none" }} onClick={() => onMove(1)}><ChevronRight /></IconButton>
    </Stack>
  );
}

export const MonthPicker = ({ month, onChange }: { month: string; onChange: (month: string) => void }) => (
  <Picker text={formatMonth(month)} unit="month" onMove={(by) => onChange(shiftMonth(month, by))} />
);

export const YearPicker = ({ year, onChange }: { year: number; onChange: (year: number) => void }) => (
  <Picker text={String(year)} unit="year" onMove={(by) => onChange(year + by)} />
);
