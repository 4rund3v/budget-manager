import { Alert, Button, Dialog, DialogActions, DialogContent, DialogTitle, MenuItem, Stack, TextField } from "@mui/material";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { errorText, request } from "./api";

const addNew = "new";

interface Props {
  label: string;
  value: string;
  onChange: (id: string) => void;
  options: { id: number; name: string }[];
  required?: boolean;
  /** What leaving it empty means. */
  none?: string;
  /** What a new item is called, such as "person". */
  noun: string;
  path: string;
  /** Other fields a new item needs. */
  extra?: Record<string, unknown>;
}

/** A list to choose from that can also add an item, so nobody has to leave a half-filled form. */
export function NameField({ label, value, onChange, options, required = false, none = "None", noun, path, extra }: Props) {
  const [adding, setAdding] = useState(false);
  const [name, setName] = useState("");
  const client = useQueryClient();
  const add = useMutation({
    mutationFn: () => request<{ id: number }>("POST", path, { name, ...extra }),
    onSuccess: async ({ id }) => {
      await client.invalidateQueries();
      onChange(String(id));
      setAdding(false);
      setName("");
    },
  });
  return (
    <>
      <TextField select required={required} label={label} value={value}
        onChange={(e) => { if (e.target.value === addNew) setAdding(true); else onChange(e.target.value); }}>
        {!required && <MenuItem value="">{none}</MenuItem>}
        {options.map((o) => <MenuItem key={o.id} value={String(o.id)}>{o.name}</MenuItem>)}
        <MenuItem value={addNew} sx={{ color: "primary.main" }}>Add {noun}</MenuItem>
      </TextField>
      <Dialog open={adding} fullWidth maxWidth="xs" onClose={() => setAdding(false)}>
        <DialogTitle>Add {noun}</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ pt: 1 }}>
            <TextField autoFocus label="Name" value={name} onChange={(e) => setName(e.target.value)}
              onKeyDown={(e) => { if (e.key === "Enter") { e.preventDefault(); add.mutate(); } }} />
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
