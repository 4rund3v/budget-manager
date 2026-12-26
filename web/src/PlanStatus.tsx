import CheckCircle from "@mui/icons-material/CheckCircle";
import Schedule from "@mui/icons-material/Schedule";
import WarningAmber from "@mui/icons-material/WarningAmber";
import { Box, Link as TextLink, Typography } from "@mui/material";
import { Link } from "react-router";
import type { GoalOutlook } from "./api";
import { formatMonth, formatRupees } from "./format";

/** Whether saving for a goal is on plan, ahead or behind. */
export function PlanStatus({ outlook }: { outlook: GoalOutlook }) {
  const current = outlook.periods.at(-1);
  if (!current && outlook.plan.length > 0) return <Typography variant="body2" color="text.secondary">Your plan has not started yet.</Typography>;
  if (!current) {
    return <Typography variant="body2" color="text.secondary">No saving plan yet. <TextLink component={Link} to="/goals">Set one under Goals.</TextLink></Typography>;
  }
  const period = outlook.frequency === "yearly" ? "this financial year" : `for ${formatMonth(current.startsOn.slice(0, 7))}`;
  const left = current.planned - current.saved;
  const lines: [typeof Schedule, string, string][] = [
    left > 0 ? [Schedule, "text.secondary", `${formatRupees(left)} still to save ${period}`] : [CheckCircle, "success.main", `Plan met ${period}`],
  ];
  if (outlook.behind > 0) lines.unshift([WarningAmber, "warning.main", `${formatRupees(outlook.behind)} behind from earlier`]);
  if (outlook.behind < 0) lines.unshift([CheckCircle, "success.main", `${formatRupees(-outlook.behind)} ahead from earlier`]);
  return lines.map(([Icon, color, text]) => (
    <Box key={text} sx={{ display: "flex", alignItems: "center", gap: 0.75, mt: 0.5 }}>
      <Icon aria-hidden fontSize="small" sx={{ color }} /><Typography variant="body2">{text}</Typography>
    </Box>
  ));
}
