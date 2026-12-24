import { Box, Button, Link as TextLink, Paper, Stack, Typography } from "@mui/material";
import { useState } from "react";
import { Link } from "react-router";
import { type Goal, type Investment, usePeople, useSavings } from "../api";
import { AddMoney } from "../AddMoney";
import { formatDate, formatRupees } from "../format";
import { UpdateValues } from "../UpdateValues";
import { Gain, InvestmentDialog, WorthSummary } from "./Goals";
import { ValueDialog } from "./InvestmentPage";

export function Investments() {
  const { goals = [], investments = [] } = useSavings().data ?? {};
  const [adding, setAdding] = useState(false);
  const [updating, setUpdating] = useState(false);
  const [showClosed, setShowClosed] = useState(false);
  const active = investments.filter((i) => !i.archived);
  const closed = investments.filter((i) => i.archived);
  return (
    <Stack spacing={3}>
      <Stack direction="row" useFlexGap spacing={1} sx={{ alignItems: "center", flexWrap: "wrap" }}>
        <Typography variant="h5" component="h1" sx={{ mr: "auto" }}>Investments</Typography>
        {active.length > 0 && <Button onClick={() => setUpdating(true)}>Update all values</Button>}
        <Button variant="contained" onClick={() => setAdding(true)}>Add investment</Button>
      </Stack>
      {investments.length === 0 ? (
        <Typography color="text.secondary">Add your PPF, EPF, mutual funds and shares. Each one belongs to a goal.</Typography>
      ) : (
        <WorthSummary goals={goals} />
      )}
      <Box sx={{ display: "grid", gap: 2, gridTemplateColumns: { xs: "minmax(0, 1fr)", sm: "repeat(auto-fill, minmax(330px, 1fr))" } }}>
        {(showClosed ? investments : active).map((i) => <InvestmentCard key={i.id} investment={i} goal={goals.find((g) => g.id === i.goalId)} />)}
      </Box>
      {closed.length > 0 && <Button sx={{ alignSelf: "start" }} onClick={() => setShowClosed(!showClosed)}>{showClosed ? "Hide closed" : `Show ${closed.length} closed`}</Button>}
      {updating && <UpdateValues investments={active} onClose={() => setUpdating(false)} />}
      {adding && <InvestmentDialog goals={goals} onClose={() => setAdding(false)} />}
    </Stack>
  );
}

function InvestmentCard({ investment, goal }: { investment: Investment; goal: Goal | undefined }) {
  const [open, setOpen] = useState<"money" | "value">();
  const close = () => setOpen(undefined);
  const { name } = investment;
  return (
    <Paper variant="outlined" component="section" sx={{ p: 2.5, display: "flex", flexDirection: "column" }}>
      <TextLink component={Link} to={`/investments/${investment.id}`} variant="h6" underline="hover" color="text.primary">{name}</TextLink>
      <Typography variant="body2" color="text.secondary">{[investment.platform, goal?.name].filter(Boolean).join(" · ")}</Typography>
      <Typography component="p" sx={{ fontSize: "1.5rem", fontWeight: 700, mt: 1.5 }}>{formatRupees(investment.value)} <Gain value={investment.value} invested={investment.invested} /></Typography>
      <Typography variant="body2" color="text.secondary">Value last updated {formatDate(investment.valuedOn)}</Typography>
      <Box sx={{ my: 1.5 }}><Shares investment={investment} /></Box>
      <Stack direction="row" useFlexGap spacing={1} sx={{ flexWrap: "wrap", mt: "auto" }}>
        <Button size="small" variant="contained" aria-label={`Add money to ${name}`} onClick={() => setOpen("money")}>Add money</Button>
        <Button size="small" variant="outlined" aria-label={`Update value of ${name}`} onClick={() => setOpen("value")}>Update value</Button>
        <Button size="small" component={Link} to={`/investments/${investment.id}`} aria-label={`History of ${name}`}>History</Button>
      </Stack>
      {open === "money" && <AddMoney investment={investment} onClose={close} />}
      {open === "value" && <ValueDialog investment={investment} onClose={close} />}
    </Paper>
  );
}

/** Whose money was put in. */
export function Shares({ investment }: { investment: Investment }) {
  const people = usePeople().data ?? [];
  const others = investment.shares.reduce((sum, s) => sum + s.amount, 0);
  const rows: [string, number][] = [
    ["Put in", investment.invested],
    ...(others > 0 ? [["You", investment.invested - others] as [string, number]] : []),
    ...investment.shares.map((s): [string, number] => [people.find((p) => p.id === s.personId)?.name ?? "", s.amount]),
  ];
  return (
    <Stack component="dl" sx={{ m: 0 }} spacing={0.5}>
      {rows.map(([label, amount], n) => (
        <Stack key={label} direction="row" sx={{ justifyContent: "space-between", pl: n > 0 ? 2 : 0 }}>
          <Typography component="dt" variant="body2" color={n > 0 ? "text.secondary" : "text.primary"}>{label}</Typography>
          <Typography component="dd" variant="body2" sx={{ m: 0, fontVariantNumeric: "tabular-nums" }}>{formatRupees(amount)}</Typography>
        </Stack>
      ))}
    </Stack>
  );
}
