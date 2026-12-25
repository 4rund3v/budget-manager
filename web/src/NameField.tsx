import { Alert, Button, Dialog, DialogActions, DialogContent, DialogTitle, MenuItem, Stack, TextField } from "@mui/material";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { errorText, request } from "./api";

const addNew = "new";

interface Props {
  label: string;
  value: string;
  onChange: (id: string) => void;
  options: { id: number; name: string; parentId?: number }[];
  required?: boolean;
  /** What leaving it empty means. */
  none?: string;
  /** What a new item is called, such as "person". */
  noun: string;
  path: string;
  /** Items that a new one can be part of. */
  groups?: { id: number; name: string }[];
  /** Other fields a new item needs. */
  extra?: Record<string, unknown>;
}

/** A list to choose from that can also add an item, so nobody has to leave a half-filled form. */
export function NameField({ label, value, onChange, options, required = false, none = "None", noun, path, groups = [], extra }: Props) {
  const [adding, setAdding] = useState(false);
  const [name, setName] = useState("");
  const [group, setGroup] = useState("");
  const client = useQueryClient();
  const add = useMutation({
    mutationFn: () => request<{ id: number }>("POST", path, { name, ...(group && { parentId: Number(group) }), ...extra }),
    onSuccess: async ({ id }) => {
      await client.invalidateQueries();
      onChange(String(id));
      setAdding(false);
      setName("");
      setGroup("");
    },
  });
  return (
    <>
      <TextField select required={required} label={label} value={value}
        onChange={(e) => { if (e.target.value === addNew) setAdding(true); else onChange(e.target.value); }}>
        {!required && <MenuItem value="">{none}</MenuItem>}
        {options.map((o) => <MenuItem key={o.id} value={String(o.id)} sx={{ pl: o.parentId ? 4 : 2 }}>{o.name}</MenuItem>)}
        <MenuItem value={addNew} sx={{ color: "primary.main" }}>Add {noun}</MenuItem>
      </TextField>
      <Dialog open={adding} fullWidth maxWidth="xs" onClose={() => setAdding(false)}>
        <DialogTitle>Add {noun}</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ pt: 1 }}>
            <TextField autoFocus label="Name" value={name} onChange={(e) => setName(e.target.value)}
              onKeyDown={(e) => { if (e.key === "Enter") { e.preventDefault(); add.mutate(); } }} />
            {groups.length > 0 && (
              <TextField select label="Inside (optional)" value={group} onChange={(e) => setGroup(e.target.value)}>
                <MenuItem value="">Nothing, it is a main category</MenuItem>
                {groups.map((g) => <MenuItem key={g.id} value={String(g.id)}>{g.name}</MenuItem>)}
              </TextField>
            )}
            {add.error && <Alert severity="error">{errorText(add.error)}</Alert>}
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => setAdding(false)}>Cancel</Button>
          <Button variant="contained" loading={add.isPending} disabled={!name.trim()} onClick={() => add.mutate()}>Add</Button>
        </DialogActions>
      </Dialog>
    </>
  );
}
