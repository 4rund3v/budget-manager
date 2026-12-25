import { MenuItem, TextField } from "@mui/material";
import type { ReactNode } from "react";

interface FieldProps {
  label: string;
  value: string;
  onChange: (value: string) => void;
  required?: boolean;
  help?: ReactNode;
  autoFocus?: boolean;
}

export const TextInput = ({ onChange, help, ...props }: FieldProps) => (
  <TextField {...props} helperText={help} onChange={(e) => onChange(e.target.value)} />
);

export const AmountInput = ({ onChange, help, ...props }: FieldProps) => (
  <TextField {...props} helperText={help} onChange={(e) => onChange(e.target.value)}
    slotProps={{ htmlInput: { inputMode: "decimal", autoComplete: "off" } }} />
);

export const DateInput = ({ onChange, help, ...props }: FieldProps) => (
  <TextField {...props} type="date" helperText={help} onChange={(e) => onChange(e.target.value)} slotProps={{ inputLabel: { shrink: true } }} />
);

/** The month an entry counts towards. Empty lets the server choose. */
export const MonthInput = ({ onChange, help, ...props }: FieldProps) => (
  <TextField {...props} type="month" helperText={help} onChange={(e) => onChange(e.target.value)} slotProps={{ inputLabel: { shrink: true } }} />
);

export const SelectInput = ({ onChange, help, options, ...props }: FieldProps & { options: [string, string][] }) => (
  <TextField {...props} select helperText={help} onChange={(e) => onChange(e.target.value)}>
    {options.map(([id, text]) => <MenuItem key={id} value={id}>{text}</MenuItem>)}
  </TextField>
);

/** Reads an amount someone typed, such as "1,50,000", as whole rupees rounded up. */
export const toRupees = (text: string) => Math.ceil(Number(text.replaceAll(",", "") || 0));
