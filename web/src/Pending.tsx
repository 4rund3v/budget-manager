import { Button, List, ListItem, ListItemText, Paper, Stack, TextField, Typography } from "@mui/material";
import { useState } from "react";
import { type PendingItem, errorText, useChange } from "./api";
import { formatDate } from "./format";

export function Pending({ items }: { items: PendingItem[] }) {
  return (
    <section>
      <Typography variant="h6" component="h2" gutterBottom>Bills to confirm</Typography>
      <Paper variant="outlined">
        <List disablePadding>{items.map((item) => <PendingRow key={`${item.ruleId}/${item.dueOn}`} item={item} />)}</List>
      </Paper>
    </section>
  );
}

function PendingRow({ item }: { item: PendingItem }) {
  const [amount, setAmount] = useState(String(item.expected));
  const change = useChange();
  const send = (action: string, body?: unknown) =>
    change.mutate({ method: "POST", path: `/recurring/${item.ruleId}/occurrences/${item.dueOn}/${action}`, body });
  return (
    <ListItem component="div">
      <Stack component="form" direction="row" spacing={1} useFlexGap sx={{ width: "100%", alignItems: "center", flexWrap: "wrap" }}
        onSubmit={(e) => { e.preventDefault(); send("confirm", { amount }); }}>
        <ListItemText primary={item.name} secondary={change.error ? errorText(change.error) : formatDate(item.dueOn)} />
        <TextField required size="small" label="Amount (₹)" value={amount} onChange={(e) => setAmount(e.target.value)}
          sx={{ width: 110 }} slotProps={{ htmlInput: { inputMode: "decimal" } }} />
        <Button type="submit" loading={change.isPending}>Confirm</Button>
        <Button color="inherit" disabled={change.isPending} onClick={() => send("skip")}>Skip</Button>
      </Stack>
    </ListItem>
  );
}
