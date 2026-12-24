import { Typography } from "@mui/material";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { type Investment, request } from "./api";
import { AmountInput, DateInput, toRupees } from "./fields";
import { FormDialog } from "./FormDialog";
import { formatRupees, today } from "./format";

/** Updates what several investments are worth in one go. */
export function UpdateValues({ investments, onClose }: { investments: Investment[]; onClose: () => void }) {
  const [values, setValues] = useState<Record<number, string>>({});
  const [date, setDate] = useState(today());
  const client = useQueryClient();
  const change = useMutation({
    mutationFn: async () => {
      // Saving a day's value again replaces it, so trying again after a failure is safe.
      for (const { id } of investments) {
        if (values[id]) await request("POST", `/investments/${id}/values`, { value: toRupees(values[id]), date });
      }
    },
    onSuccess: onClose,
    onSettled: () => client.invalidateQueries(),
  });
  return (
    <FormDialog title="Update values" onClose={onClose} onSave={() => change.mutate()} change={change}>
      <Typography variant="body2" color="text.secondary">Enter what each is worth. Leave the ones that have not changed empty.</Typography>
      <DateInput required label="On" value={date} onChange={setDate} />
      {investments.map((i, n) => (
        <AmountInput key={i.id} autoFocus={n === 0} label={`${i.name} (₹)`} value={values[i.id] ?? ""}
          onChange={(value) => setValues({ ...values, [i.id]: value })} help={`Now ${formatRupees(i.value)}`} />
      ))}
    </FormDialog>
  );
}
