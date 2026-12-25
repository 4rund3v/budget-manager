import { useState } from "react";
import { type Investment, methods, useAccounts, useChange, usePeople } from "./api";
import { AmountInput, DateInput, MonthInput, SelectInput, TextInput } from "./fields";
import { FormDialog } from "./FormDialog";
import { formatRupees, today } from "./format";
import { NameField } from "./NameField";

const mine = "mine", salary = "salary", someone = "someone";

interface Props {
  investment: Investment;
  /** The person whose money it is, if already known. */
  personId?: number;
  onClose: () => void;
}

/** Adds money to an investment, whoever it comes from. */
export function AddMoney({ investment, personId, onClose }: Props) {
  const accounts = (useAccounts().data ?? []).filter((a) => !a.archived && a.type !== "credit_card");
  const people = usePeople().data ?? [];
  const [source, setSource] = useState(personId ? someone : mine);
  const [person, setPerson] = useState(String(personId ?? ""));
  const [account, setAccount] = useState("");
  const [amount, setAmount] = useState("");
  const [date, setDate] = useState(today());
  const [month, setMonth] = useState("");
  const [note, setNote] = useState("");
  const [timing, setTiming] = useState("new");
  const [clientKey] = useState(() => crypto.randomUUID());
  const change = useChange(onClose);
  const opening = source !== mine && timing === "opening";

  const save = () => {
    const shared = { amount, date: opening ? investment.openedOn : date, note, clientKey };
    const type = accounts.find((a) => String(a.id) === account)?.type ?? "bank";
    change.mutate(source === mine
      ? { method: "POST", path: "/entries", body: { ...shared, month, kind: "saving", accountId: Number(account), investmentId: investment.id, paymentMethod: methods[type] } }
      : { method: "POST", path: `/investments/${investment.id}/contributions`, body: { ...shared, personId: source === someone ? Number(person) : 0, opening } });
  };
  return (
    <FormDialog title={`Add money to ${investment.name}`} onClose={onClose} onSave={save} change={change}>
      <SelectInput required label="Whose money?" value={source} onChange={setSource}
        options={[[mine, "Mine, from an account"], [salary, "My salary or employer, before it reaches my bank"], [someone, "Someone else's"]]}
        help={source === mine ? "Lowers the account and counts as saved." : "Raises the investment and its goal. Your accounts and reports stay the same."} />
      {source === someone && <NameField required label="Person" noun="person" path="/people" value={person} onChange={setPerson} options={people} />}
      {source === mine && <SelectInput required label="From account" value={account} onChange={setAccount} options={accounts.map((a) => [String(a.id), a.name])} />}
      {source !== mine && investment.openingInvested > 0 && (
        <SelectInput label="Is it already counted?" value={timing} onChange={setTiming} options={[
          ["new", "No, it is new money"], ["opening", `Yes, it is part of the first ${formatRupees(investment.openingInvested)}`],
        ]} help={opening ? "Records whose money it was. The total stays the same." : undefined} />
      )}
      <AmountInput required label="Amount (₹)" value={amount} onChange={setAmount} />
      {!opening && <DateInput required label="Date" value={date} onChange={setDate} />}
      {source === mine && <MonthInput label="Counts towards" value={month} onChange={setMonth} help={month ? undefined : "Chosen from the date. From the 25th, it counts for next month, like your salary."} />}
      <TextInput label="Note" value={note} onChange={setNote} />
    </FormDialog>
  );
}
