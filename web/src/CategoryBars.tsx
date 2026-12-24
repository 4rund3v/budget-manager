import { Box, LinearProgress, List, ListItem, ListItemButton, Paper, Stack, Typography } from "@mui/material";
import { Link } from "react-router";
import type { CategoryTotal } from "./api";
import { formatRupees } from "./format";
import { CategoryIcon } from "./icons";

/** Spending by category, largest first. linkTo opens a category's entries. */
export function CategoryBars({ categories, linkTo }: { categories: CategoryTotal[]; linkTo?: (categoryId: number) => string }) {
  if (categories.length === 0) return <Typography color="text.secondary">Nothing spent yet.</Typography>;
  const largest = Math.max(1, ...categories.map((c) => c.amount));
  return (
    <Paper variant="outlined">
      <List disablePadding>
        {categories.map((c) => {
          const row = (
            <Stack direction="row" spacing={1.5} sx={{ width: "100%", alignItems: "center" }}>
            <CategoryIcon name={c.name} />
            <Box sx={{ flex: 1, minWidth: 0 }}>
              <Stack direction="row" sx={{ justifyContent: "space-between" }}>
                <span>{c.name}</span>
                <Box component="span" sx={{ fontVariantNumeric: "tabular-nums" }}>{formatRupees(c.amount)}</Box>
              </Stack>
              <LinearProgress aria-hidden variant="determinate" value={Math.max(0, (c.amount / largest) * 100)} sx={{ mt: 0.5 }} />
            </Box>
            </Stack>
          );
          // Cashback without a category has no page of its own.
          return linkTo && c.categoryId !== 0
            ? <ListItemButton key={c.categoryId} component={Link} to={linkTo(c.categoryId)}>{row}</ListItemButton>
            : <ListItem key={c.categoryId}>{row}</ListItem>;
        })}
      </List>
    </Paper>
  );
}
