import {
  Alert, Button, Dialog, DialogActions, DialogContent, DialogTitle, List, ListItemButton, ListItemText, Paper, Stack,
  TextField, Typography,
} from "@mui/material";
import { useState } from "react";
import { Link, useParams } from "react-router";
import { type Event, errorText, useChange, useEntries, useEvents, useEventSpending } from "../api";
import { CategoryBars } from "../CategoryBars";
import { EntryForm } from "../EntryForm";
import { EntryList } from "../EntryList";
import { formatDate, formatRupees, today } from "../format";

const dates = (e: Event) => (e.endsOn ? `${formatDate(e.startsOn)} to ${formatDate(e.endsOn)}` : `From ${formatDate(e.startsOn)}`);

export function Events() {
  const events = useEvents().data ?? [];
  const [adding, setAdding] = useState(false);
  return (
    <Stack spacing={2}>
      <Stack direction="row" sx={{ justifyContent: "space-between", alignItems: "center" }}>
        <Typography variant="h5" component="h1">Events</Typography>
        <Button onClick={() => setAdding(true)}>Add event</Button>
      </Stack>
      {events.length === 0 ? <Typography color="text.secondary">Add a trip, wedding or festival to see what it cost in total.</Typography> : (
        <Paper variant="outlined">
          <List disablePadding>
            {events.map((e) => (
              <ListItemButton key={e.id} component={Link} to={`/events/${e.id}`}>
                <ListItemText primary={e.name} secondary={dates(e)} />
                <Typography sx={{ fontVariantNumeric: "tabular-nums" }}>{formatRupees(e.expense)}</Typography>
              </ListItemButton>
            ))}
          </List>
        </Paper>
      )}
      {adding && <EventDialog onClose={() => setAdding(false)} />}
    </Stack>
  );
}

export function EventPage() {
  const { id = "" } = useParams();
  const event = useEvents().data?.find((e) => String(e.id) === id);
  const spending = useEventSpending(id);
  const entries = useEntries(`event=${id}`);
  const [editing, setEditing] = useState(false);
  const [adding, setAdding] = useState(false);
  if (!event) return null;
  return (
    <Stack spacing={2}>
      <Stack direction="row" sx={{ alignItems: "center" }}>
        <Typography variant="h5" component="h1" sx={{ mr: "auto" }}>{event.name}</Typography>
        <Button onClick={() => setEditing(true)}>Edit</Button>
        <Button onClick={() => setAdding(true)}>Add to event</Button>
      </Stack>
      <Typography color="text.secondary">{dates(event)}</Typography>
      <Typography variant="h6" component="p">
        Spent {formatRupees(event.expense)}{event.income > 0 && `, received ${formatRupees(event.income)}`}
      </Typography>
      {spending.data && <CategoryBars categories={spending.data} />}
      <Stack direction="row" sx={{ justifyContent: "space-between", alignItems: "center" }}>
        <Typography variant="h6" component="h2">Entries</Typography>
        <Button component="a" href={`/api/export?event=${id}`} download={`${event.name}.csv`}>Download CSV</Button>
      </Stack>
      {entries.data && <EntryList entries={entries.data} />}
      {editing && <EventDialog event={event} onClose={() => setEditing(false)} />}
      {adding && <EntryForm preset={{ eventId: event.id }} onClose={() => setAdding(false)} />}
    </Stack>
  );
}

function EventDialog({ event, onClose }: { event?: Event; onClose: () => void }) {
  const [name, setName] = useState(event?.name ?? "");
  const [startsOn, setStartsOn] = useState(event?.startsOn ?? today());
  const [endsOn, setEndsOn] = useState(event?.endsOn ?? "");
  const change = useChange(onClose);
  return (
    <Dialog open fullWidth maxWidth="xs" onClose={onClose}>
      <form onSubmit={(e) => {
        e.preventDefault();
        change.mutate({ method: event ? "PUT" : "POST", path: event ? `/events/${event.id}` : "/events", body: { name, startsOn, endsOn } });
      }}>
        <DialogTitle>{event ? `Edit ${event.name}` : "Add event"}</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ pt: 1 }}>
            <TextField required autoFocus label="Name" value={name} onChange={(e) => setName(e.target.value)} />
            <TextField required type="date" label="Starts" value={startsOn} onChange={(e) => setStartsOn(e.target.value)} slotProps={{ inputLabel: { shrink: true } }} />
            <TextField type="date" label="Ends (optional)" value={endsOn} onChange={(e) => setEndsOn(e.target.value)} slotProps={{ inputLabel: { shrink: true } }} />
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
