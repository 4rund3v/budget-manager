import { List, ListItemButton, ListItemText, Paper, Typography } from "@mui/material";
import { useState } from "react";
import { type Entry, useAccounts, useCategories, useEvents, usePeople, useSavings } from "./api";
import { EntryForm } from "./EntryForm";
import { CategoryIcon } from "./icons";
import { formatDate, formatRupees } from "./format";

/** Entries that open for editing when tapped. */
export function EntryList({ entries }: { entries: Entry[] }) {
  const accounts = useAccounts().data ?? [];
  const categories = useCategories().data ?? [];
  const people = usePeople().data ?? [];
  const events = useEvents().data ?? [];
  const investments = useSavings().data?.investments ?? [];
  const [editing, setEditing] = useState<Entry>();
  const name = (list: { id: number; name: string }[], id?: number) => list.find((item) => item.id === id)?.name ?? "";

  const title = (e: Entry) => {
    if (e.kind === "transfer") return `${name(accounts, e.accountId)} to ${name(accounts, e.toAccountId)}`;
    if (e.kind === "saving") return `Saved in ${name(investments, e.investmentId)}`;
    if (e.kind === "withdrawal") return `Withdrawn from ${name(investments, e.investmentId)}`;
    if (e.kind === "adjustment") return "Balance adjustment";
    if (e.kind === "cashback") return e.categoryId ? `Cashback, ${name(categories, e.categoryId)}` : "Cashback";
    return name(categories, e.categoryId);
  };
  const details = (e: Entry) =>
    [formatDate(e.date), e.kind === "transfer" ? "Transfer" : name(accounts, e.accountId), name(people, e.personId), name(events, e.eventId), e.note]
      .filter(Boolean).join(" · ");
  const sign = (e: Entry) => (["income", "cashback", "withdrawal"].includes(e.kind) ? "+" : "");

  if (entries.length === 0) return <Typography color="text.secondary">No entries.</Typography>;
  return (
    <>
      <Paper variant="outlined">
        <List disablePadding>
          {entries.map((e) => (
            <ListItemButton key={e.id} onClick={() => setEditing(e)} sx={{ gap: 2 }}>
              <CategoryIcon name={name(categories, e.categoryId)} kind={e.kind} />
              <ListItemText primary={title(e)} secondary={details(e)} />
              <Typography noWrap sx={{ fontVariantNumeric: "tabular-nums", fontWeight: 600, flexShrink: 0, color: sign(e) ? "success.main" : "text.primary" }}>{sign(e)}{formatRupees(e.amount)}</Typography>
            </ListItemButton>
          ))}
        </List>
      </Paper>
      {editing && <EntryForm entry={editing} onClose={() => setEditing(undefined)} />}
    </>
  );
}
