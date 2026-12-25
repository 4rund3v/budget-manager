import { useMediaQuery } from "@mui/material";

// Checked for colour blindness as a set, so keep the order. The last is for "Other".
const light = { series: ["#257de0", "#f47230", "#00b894", "#f2a600", "#ee7fac"], other: "#9aa8a4" };
const dark = { series: ["#338ced", "#e76624", "#00a888", "#d28e05", "#e24d8b"], other: "#6d7b77" };

/** Chart colours for the current light or dark mode. Printing always uses light. */
export const useChartColors = () => (useMediaQuery("(prefers-color-scheme: dark)") ? dark : light);
