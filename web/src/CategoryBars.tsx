import { Box, LinearProgress, List, ListItem, ListItemButton, Paper, Stack, Typography } from "@mui/material";
import { Fragment, type ReactNode } from "react";
import { Link } from "react-router";
import type { CategoryTotal } from "./api";
import { divisions } from "./categories";
import { formatRupees } from "./format";
import { CategoryIcon } from "./icons";

interface Props {
  categories: CategoryTotal[];
  /** Where a category's entries are. */
  linkTo?: (categoryId: number) => string;
}

/** Spending by category, largest first, with the parts of each one under it. */
export function CategoryBars({ categories, linkTo }: Props) {
  if (categories.length === 0) return <Typography color="text.secondary">Nothing spent yet.</Typography>;
  const largest = Math.max(1, ...categories.map((c) => c.amount));
  const amount = (c: CategoryTotal) => <Box component="span" sx={{ fontVariantNumeric: "tabular-nums" }}>{formatRupees(c.amount)}</Box>;
  // Cashback without a category, and what was recorded on a main category itself, have no page of their own.
  const item = (c: CategoryTotal, row: ReactNode, pl: number, linked: boolean) => (linkTo && linked
    ? <ListItemButton component={Link} to={linkTo(c.categoryId)} sx={{ pl, ...(pl > 2 && { py: 0.25 }) }}>{row}</ListItemButton>
    : <ListItem sx={{ pl, ...(pl > 2 && { py: 0.25 }) }}>{row}</ListItem>);
  return (
    <Paper variant="outlined">
      <List disablePadding>
        {categories.map((c) => (
          <Fragment key={c.categoryId}>
            {item(c, (
              <Stack direction="row" spacing={1.5} sx={{ width: "100%", alignItems: "center" }}>
                <CategoryIcon name={c.name} />
                <Box sx={{ flex: 1, minWidth: 0 }}>
                  <Stack direction="row" sx={{ justifyContent: "space-between" }}><span>{c.name}</span>{amount(c)}</Stack>
                  <LinearProgress aria-hidden variant="determinate" value={Math.max(0, (c.amount / largest) * 100)} sx={{ mt: 0.5 }} />
                </Box>
              </Stack>
            ), 2, c.categoryId !== 0)}
            {divisions(c).map((part) => (
              <Fragment key={part.categoryId}>
                {item(part, (
                  <Stack direction="row" sx={{ width: "100%", justifyContent: "space-between", typography: "body2", color: "text.secondary" }}>
                    <span>{part.name}</span>{amount(part)}
                  </Stack>
                ), 8.25, part.categoryId !== c.categoryId)}
              </Fragment>
            ))}
          </Fragment>
        ))}
      </List>
    </Paper>
  );
}
