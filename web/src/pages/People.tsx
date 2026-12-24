import {
  Alert, Button, Dialog, DialogActions, DialogContent, DialogTitle, List, ListItem, ListItemText, MenuItem, Paper, Stack,
  TextField, Typography,
} from "@mui/material";
import { useState } from "react";
import { Link, useParams } from "react-router";
import { type Entry, type Person, errorText, useCategories, useChange, useEntries, usePeople } from "../api";
import { EntryForm } from "../EntryForm";
import { EntryList } from "../EntryList";
import { formatRupees } from "../format";

const owes = (p: Person) => {
  if (p.balance === 0) return "Settled";
  return p.balance > 0 ? `Owes you ${formatRupees(p.balance)}` : `You owe ${formatRupees(-p.balance)}`;
};

export function People() {
  const people = usePeople().data ?? [];
  const [adding, setAdding] = useState(false);
  const sum = (sign: number) => people.reduce((total, p) => total + Math.max(0, p.balance * sign), 0);
  return (
    <Stack spacing={2}>
      <Stack direction="row" sx={{ justifyContent: "space-between", alignItems: "center" }}>
        <Typography variant="h5" component="h1">People</Typography>
        <Button onClick={() => setAdding(true)}>Add person</Button>
      </Stack>
      {people.length === 0 ? <Typography color="text.secondary">Add people you lend to or borrow from.</Typography> : (
        <>
          <Typography>Owed to you: {formatRupees(sum(1))}. You owe: {formatRupees(sum(-1))}.</Typography>
          <Paper variant="outlined">
            <List disablePadding>
              {people.map((p) => (
                <ListItem key={p.id} divider sx={{ gap: 1, "&:last-child": { borderBottom: 0 } }}>
                  <ListItemText primary={p.name} secondary={owes(p)} />
                  <Button component={Link} to={`/people/${p.id}`} aria-label={`Open ${p.name}`}>Open</Button>
                </ListItem>
              ))}
            </List>
          </Paper>
        </>
      )}
      {adding && <PersonDialog onClose={() => setAdding(false)} />}
    </Stack>
  );
}

export function PersonPage() {
  const { id = "" } = useParams();
  const person = usePeople().data?.find((p) => String(p.id) === id);
  const entries = useEntries(`person=${id}`);
  const loans = (useCategories().data ?? []).filter((c) => c.isLoan);
  const [form, setForm] = useState<Partial<Entry>>();
  const [editing, setEditing] = useState(false);
  const writeOff = useChange();
  if (!person) return null;

  const start = (name: string, amount?: number) => {
    const category = loans.find((c) => c.name === name);
    setForm({ kind: category?.kind ?? "expense", personId: person.id, ...(category && { categoryId: category.id }), ...(amount && { amount }) });
  };
  const settle = person.balance > 0 ? "Loan returned to me" : "Loan I repaid";
  return (
    <Stack spacing={2}>
      <Stack direction="row" sx={{ justifyContent: "space-between", alignItems: "center" }}>
        <Typography variant="h5" component="h1">{person.name}</Typography>
        <Button onClick={() => setEditing(true)}>Edit</Button>
      </Stack>
      <Typography variant="h6" component="p">{owes(person)}</Typography>
      <Stack direction="row" useFlexGap spacing={1} sx={{ flexWrap: "wrap" }}>
        {person.balance !== 0 && (
          <Button variant="contained" onClick={() => start(settle, Math.abs(person.balance))}>
            {person.balance > 0 ? "Record money returned" : "Record repayment"}
          </Button>
        )}
        <Button variant="outlined" onClick={() => start("Lent")}>Lend</Button>
        <Button variant="outlined" onClick={() => start("Borrowed")}>Borrow</Button>
        {person.balance !== 0 && (
          <Button color="inherit" disabled={writeOff.isPending} onClick={() => {
            if (confirm(`Write off ${formatRupees(Math.abs(person.balance))}? No money moves and reports do not change.`)) {
              writeOff.mutate({ method: "PUT", path: `/people/${person.id}`, body: { name: person.name, openingBalance: person.openingBalance - person.balance } });
            }
          }}>Write off</Button>
        )}
      </Stack>
      {writeOff.error && <Alert severity="error">{errorText(writeOff.error)}</Alert>}
      {entries.data && <EntryList entries={entries.data} />}
      {form && <EntryForm preset={form} onClose={() => setForm(undefined)} />}
      {editing && <PersonDialog person={person} onClose={() => setEditing(false)} />}
    </Stack>
  );
}

function PersonDialog({ person, onClose }: { person?: Person; onClose: () => void }) {
  const [name, setName] = useState(person?.name ?? "");
  const [owed, setOwed] = useState(person?.openingBalance ? String(Math.abs(person.openingBalance)) : "");
  const [mine, setMine] = useState((person?.openingBalance ?? 0) < 0);
  const change = useChange(onClose);
  const save = () => {
    const amount = Math.ceil(Number(owed || 0));
    change.mutate({
      method: person ? "PUT" : "POST", path: person ? `/people/${person.id}` : "/people",
      body: { name, openingBalance: mine ? -amount : amount },
    });
  };
  return (
    <Dialog open fullWidth maxWidth="xs" onClose={onClose}>
      <form onSubmit={(e) => { e.preventDefault(); save(); }}>
        <DialogTitle>{person ? `Edit ${person.name}` : "Add person"}</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ pt: 1 }}>
            <TextField required autoFocus label="Name" value={name} onChange={(e) => setName(e.target.value)} />
            <TextField type="number" label="Already owed (₹)" value={owed} onChange={(e) => setOwed(e.target.value)}
              helperText="From before you started recording loans here." slotProps={{ htmlInput: { min: 0 } }} />
            <TextField select label="Who owes it" value={mine ? "me" : "them"} onChange={(e) => setMine(e.target.value === "me")}>
              <MenuItem value="them">They owe me</MenuItem>
              <MenuItem value="me">I owe them</MenuItem>
            </TextField>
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
