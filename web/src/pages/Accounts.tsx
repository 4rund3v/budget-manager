import {
  Alert, Button, Dialog, DialogActions, DialogContent, DialogTitle, List, ListItem, ListItemText, MenuItem,
  Paper, Stack, TextField, Typography,
} from "@mui/material";
import { useState } from "react";
import { type Account, type AccountType, errorText, useAccounts, useCategories, useChange } from "../api";
import { EntryForm } from "../EntryForm";
import { formatRupees, today } from "../format";

const groups: [string, AccountType[]][] = [
  ["Bank and wallets", ["bank", "wallet"]], ["Credit cards", ["credit_card"]], ["Cash in hand", ["cash"]],
];

export function Accounts() {
  const accounts = (useAccounts().data ?? []).filter((a) => !a.archived);
  const [adding, setAdding] = useState(false);
  const [paying, setPaying] = useState<Account>();
  const [counting, setCounting] = useState<Account>();
  const [editing, setEditing] = useState<Account>();
  return (
    <Stack spacing={3}>
      <Stack direction="row" sx={{ justifyContent: "space-between", alignItems: "center" }}>
        <Typography variant="h5" component="h1">Accounts</Typography>
        <Button onClick={() => setAdding(true)}>Add account</Button>
      </Stack>
      {accounts.length === 0 && <Typography color="text.secondary">Add your bank account, cards, wallets and cash to begin.</Typography>}
      {groups.map(([title, types]) => {
        const members = accounts.filter((a) => types.includes(a.type));
        return members.length > 0 && (
          <section key={title}>
            <Typography variant="subtitle1" component="h2" gutterBottom>{title}</Typography>
            <Paper variant="outlined">
              <List disablePadding>
                {members.map((a) => (
                  <ListItem key={a.id} divider sx={{ gap: 1, "&:last-child": { borderBottom: 0 } }}>
                    <ListItemText primary={a.name} secondary={a.dueDay ? `${a.balance < 0 ? "Owed, due" : "Due"} on day ${a.dueDay}` : undefined} />
                    <Typography noWrap sx={{ fontVariantNumeric: "tabular-nums", flexShrink: 0 }}>
                      {formatRupees(a.type === "credit_card" ? Math.abs(a.balance) : a.balance)}
                    </Typography>
                    {a.type === "credit_card"
                      ? <Button size="small" disabled={a.balance >= 0} onClick={() => setPaying(a)}>Pay bill</Button>
                      : <Button size="small" onClick={() => setCounting(a)}>Correct</Button>}
                    <Button size="small" aria-label={`Edit ${a.name}`} onClick={() => setEditing(a)}>Edit</Button>
                  </ListItem>
                ))}
              </List>
            </Paper>
          </section>
        );
      })}
      {editing && <EditAccount account={editing} onClose={() => setEditing(undefined)} />}
      {adding && <AddAccount onClose={() => setAdding(false)} />}
      {paying && (
        <EntryForm preset={{ kind: "transfer", toAccountId: paying.id, amount: -paying.balance, note: `${paying.name} bill` }}
          onClose={() => setPaying(undefined)} />
      )}
      {counting && <CorrectBalance account={counting} onClose={() => setCounting(undefined)} />}
    </Stack>
  );
}

function AddAccount({ onClose }: { onClose: () => void }) {
  const [name, setName] = useState("");
  const [type, setType] = useState<AccountType>("bank");
  const [balance, setBalance] = useState("");
  const [dueDay, setDueDay] = useState("");
  const [statementDay, setStatementDay] = useState("");
  const change = useChange(onClose);
  const isCard = type === "credit_card";
  const save = () => {
    const amount = Math.ceil(Number(balance || 0));
    change.mutate({
      method: "POST", path: "/accounts",
      body: { name, type, openingBalance: isCard ? -amount : amount, openedOn: today(), dueDay: isCard ? Number(dueDay) : null, statementDay: isCard && statementDay ? Number(statementDay) : null },
    });
  };
  return (
    <Dialog open fullWidth maxWidth="xs" onClose={onClose}>
      <form onSubmit={(e) => { e.preventDefault(); save(); }}>
        <DialogTitle>Add account</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ pt: 1 }}>
            <TextField required autoFocus label="Name" value={name} onChange={(e) => setName(e.target.value)} />
            <TextField select label="Type" value={type} onChange={(e) => setType(e.target.value as AccountType)}>
              <MenuItem value="bank">Bank account</MenuItem>
              <MenuItem value="credit_card">Credit card</MenuItem>
              <MenuItem value="wallet">Wallet (Amazon Pay, Pluxee)</MenuItem>
              <MenuItem value="cash">Cash in hand</MenuItem>
            </TextField>
            <TextField type="number" label={isCard ? "Amount owed now (₹)" : "Balance now (₹)"} value={balance}
              onChange={(e) => setBalance(e.target.value)} />
            {isCard && <CardDays statementDay={statementDay} dueDay={dueDay} onStatementDay={setStatementDay} onDueDay={setDueDay} />}
            {change.error && <Alert severity="error">{errorText(change.error)}</Alert>}
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={onClose}>Cancel</Button>
          <Button type="submit" variant="contained" loading={change.isPending}>Save</Button>
        </DialogActions>
      </form>
    </Dialog>
  );
}

/** A card's days. The statement day tells this bill apart from purchases made after it. */
function CardDays({ statementDay, dueDay, onStatementDay, onDueDay }: {
  statementDay: string; dueDay: string; onStatementDay: (day: string) => void; onDueDay: (day: string) => void;
}) {
  const limits = { htmlInput: { min: 1, max: 31 } };
  return (
    <>
      <TextField type="number" label="Statement day (optional)" value={statementDay} onChange={(e) => onStatementDay(e.target.value)}
        slotProps={limits} helperText="Lets reminders leave out purchases on the next bill." />
      <TextField required type="number" label="Payment due day" value={dueDay} onChange={(e) => onDueDay(e.target.value)} slotProps={limits} />
    </>
  );
}

function EditAccount({ account, onClose }: { account: Account; onClose: () => void }) {
  const [name, setName] = useState(account.name);
  const [statementDay, setStatementDay] = useState(String(account.statementDay ?? ""));
  const [dueDay, setDueDay] = useState(String(account.dueDay ?? ""));
  const change = useChange(onClose);
  const send = (archived: boolean) => change.mutate({
    method: "PUT", path: `/accounts/${account.id}`,
    body: { name, statementDay: statementDay ? Number(statementDay) : null, dueDay: dueDay ? Number(dueDay) : null, archived },
  });
  return (
    <Dialog open fullWidth maxWidth="xs" onClose={onClose}>
      <form onSubmit={(e) => { e.preventDefault(); send(false); }}>
        <DialogTitle>Edit {account.name}</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ pt: 1 }}>
            <TextField required autoFocus label="Name" value={name} onChange={(e) => setName(e.target.value)} />
            {account.type === "credit_card" && <CardDays statementDay={statementDay} dueDay={dueDay} onStatementDay={setStatementDay} onDueDay={setDueDay} />}
            {change.error && <Alert severity="error">{errorText(change.error)}</Alert>}
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button color="error" sx={{ mr: "auto" }} disabled={change.isPending || account.balance !== 0}
            onClick={() => { if (confirm(`Close ${account.name}? Its entries stay in your reports.`)) send(true); }}>
            {account.balance === 0 ? "Close account" : "Empty it to close"}
          </Button>
          <Button onClick={onClose}>Cancel</Button>
          <Button type="submit" variant="contained" loading={change.isPending}>Save</Button>
        </DialogActions>
      </form>
    </Dialog>
  );
}

/** Asks for the real balance and records the difference. */
function CorrectBalance({ account, onClose }: { account: Account; onClose: () => void }) {
  const [actual, setActual] = useState("");
  const [reason, setReason] = useState("untracked");
  const [clientKey] = useState(() => crypto.randomUUID());
  const untracked = useCategories().data?.find((c) => c.name === "Untracked" && c.kind === "expense");
  const change = useChange(onClose);
  const difference = actual === "" ? 0 : Math.ceil(Number(actual)) - account.balance;
  const asSpending = difference < 0 && reason === "untracked" && untracked !== undefined;
  const save = () => {
    change.mutate({
      method: "POST", path: "/entries",
      body: {
        kind: asSpending ? "expense" : "adjustment", amount: String(asSpending ? -difference : difference),
        accountId: account.id, categoryId: asSpending ? untracked.id : 0,
        paymentMethod: account.type === "cash" ? "cash" : "other", date: today(), month: "",
        note: "Balance corrected", clientKey,
      },
    });
  };
  return (
    <Dialog open fullWidth maxWidth="xs" onClose={onClose}>
      <form onSubmit={(e) => { e.preventDefault(); save(); }}>
        <DialogTitle>Correct {account.name}</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ pt: 1 }}>
            <Typography>Recorded balance: {formatRupees(account.balance)}</Typography>
            <TextField required autoFocus type="number" label="Actual balance (₹)" value={actual} onChange={(e) => setActual(e.target.value)} />
            {difference < 0 && untracked && (
              <TextField select label={`${formatRupees(-difference)} is missing`} value={reason} onChange={(e) => setReason(e.target.value)}>
                <MenuItem value="untracked">Count it as untracked spending</MenuItem>
                <MenuItem value="correct">Only correct the balance</MenuItem>
              </TextField>
            )}
            {change.error && <Alert severity="error">{errorText(change.error)}</Alert>}
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={onClose}>Cancel</Button>
          <Button type="submit" variant="contained" disabled={difference === 0} loading={change.isPending}>Save</Button>
        </DialogActions>
      </form>
    </Dialog>
  );
}
