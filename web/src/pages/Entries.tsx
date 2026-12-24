import { Alert, Button, Stack, Typography } from "@mui/material";
import { Link, useSearchParams } from "react-router";
import { errorText, useCategories, useEntries } from "../api";
import { EntryList } from "../EntryList";
import { today } from "../format";
import { MonthPicker } from "../MonthPicker";

export function Entries() {
  const [params, setParams] = useSearchParams();
  const month = params.get("month") ?? today().slice(0, 7);
  const categoryId = params.get("category") ?? "";
  const filter = `month=${month}${categoryId && `&category=${categoryId}`}`;
  const entries = useEntries(filter);
  const category = useCategories().data?.find((c) => String(c.id) === categoryId);
  return (
    <Stack spacing={2}>
      <MonthPicker month={month} onChange={(next) => setParams({ month: next, ...(categoryId ? { category: categoryId } : {}) }, { replace: true })} />
      <Stack direction="row" sx={{ alignItems: "center", flexWrap: "wrap" }}>
        <Typography variant="h6" component="h2" sx={{ mr: "auto" }}>{categoryId ? category?.name : "All entries"}</Typography>
        <Button component="a" href={`/api/export?${filter}`} download={`budget-${month}.csv`}>Download CSV</Button>
        <Button component={Link} to={`/?month=${month}`}>Month summary</Button>
      </Stack>
      {entries.error && <Alert severity="error">{errorText(entries.error)}</Alert>}
      {entries.data && <EntryList entries={entries.data} />}
    </Stack>
  );
}
