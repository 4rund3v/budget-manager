import { Alert, Button, Dialog, DialogActions, DialogContent, DialogTitle, Stack } from "@mui/material";
import type { ReactNode } from "react";
import { errorText } from "./api";

interface Props {
  title: string;
  onClose: () => void;
  onSave: () => void;
  change: { error: Error | null; isPending: boolean };
  children: ReactNode;
  /** An action on the left, such as closing an account. */
  extra?: ReactNode;
  saveLabel?: string;
}

export function FormDialog({ title, onClose, onSave, change, children, extra, saveLabel = "Save" }: Props) {
  return (
    <Dialog open fullWidth maxWidth="xs" onClose={onClose}>
      <form onSubmit={(e) => { e.preventDefault(); onSave(); }}>
        <DialogTitle>{title}</DialogTitle>
        <DialogContent>
          <Stack spacing={2} sx={{ pt: 1 }}>
            {children}
            {change.error && <Alert severity="error">{errorText(change.error)}</Alert>}
          </Stack>
        </DialogContent>
        <DialogActions>
          {extra}
          <Button onClick={onClose}>Cancel</Button>
          <Button type="submit" variant="contained" loading={change.isPending}>{saveLabel}</Button>
        </DialogActions>
      </form>
    </Dialog>
  );
}
