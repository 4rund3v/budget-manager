import { Alert, Button, Stack } from "@mui/material";
import { useState } from "react";
import { type Reminder, useReminders } from "./api";
import { EntryForm } from "./EntryForm";
import { formatDate, formatRupees } from "./format";

/** Card bills that are overdue or due within a week. */
export function Reminders() {
  const reminders = useReminders().data ?? [];
  const [paying, setPaying] = useState<Reminder>();
  if (reminders.length === 0) return null;
  return (
    <Stack spacing={1}>
      {reminders.map((r) => (
        <Alert key={r.accountId} severity={r.overdue ? "error" : "warning"}
          action={<Button color="inherit" size="small" onClick={() => setPaying(r)}>Pay bill</Button>}>
          {r.name}: {formatRupees(r.amount)} {r.overdue ? "was due" : "due"} on {formatDate(r.dueOn)}
        </Alert>
      ))}
      {paying && (
        <EntryForm preset={{ kind: "transfer", toAccountId: paying.accountId, amount: paying.amount, note: `${paying.name} bill` }}
          onClose={() => setPaying(undefined)} />
      )}
    </Stack>
  );
}
