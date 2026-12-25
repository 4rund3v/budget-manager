import AccountBalance from "@mui/icons-material/AccountBalance";
import BakeryDining from "@mui/icons-material/BakeryDining";
import Bolt from "@mui/icons-material/Bolt";
import CardGiftcard from "@mui/icons-material/CardGiftcard";
import Checkroom from "@mui/icons-material/Checkroom";
import DirectionsBus from "@mui/icons-material/DirectionsBus";
import DirectionsCar from "@mui/icons-material/DirectionsCar";
import Flight from "@mui/icons-material/Flight";
import Handshake from "@mui/icons-material/Handshake";
import HealthAndSafety from "@mui/icons-material/HealthAndSafety";
import House from "@mui/icons-material/House";
import LocalGroceryStore from "@mui/icons-material/LocalGroceryStore";
import MedicalServices from "@mui/icons-material/MedicalServices";
import Payments from "@mui/icons-material/Payments";
import PhoneIphone from "@mui/icons-material/PhoneIphone";
import Restaurant from "@mui/icons-material/Restaurant";
import Savings from "@mui/icons-material/Savings";
import Sell from "@mui/icons-material/Sell";
import ShoppingBag from "@mui/icons-material/ShoppingBag";
import SwapHoriz from "@mui/icons-material/SwapHoriz";
import Tune from "@mui/icons-material/Tune";
import TwoWheeler from "@mui/icons-material/TwoWheeler";
import WaterDrop from "@mui/icons-material/WaterDrop";
import Wifi from "@mui/icons-material/Wifi";
import { Avatar } from "@mui/material";
import type { EntryKind } from "./api";

type Icon = typeof Bolt;

// The first pattern that matches a category's name wins, so new categories often get one too.
const byName: [RegExp, Icon, string][] = [
  [/salary|income/i, Payments, "#008a17"],
  [/loan|\bemi\b/i, AccountBalance, "#6a4ce2"],
  [/lent|borrow|repay/i, Handshake, "#6a4ce2"],
  [/grocer/i, LocalGroceryStore, "#008a17"],
  [/baker|cake/i, BakeryDining, "#a87300"],
  [/food|restaurant|dining/i, Restaurant, "#d9581a"],
  [/insurance/i, HealthAndSafety, "#257de0"],
  [/medic|doctor|health/i, MedicalServices, "#d43a3b"],
  [/bike|scooter/i, TwoWheeler, "#6a4ce2"],
  [/bus|train|transport|metro/i, DirectionsBus, "#257de0"],
  [/car|fuel|petrol/i, DirectionsCar, "#257de0"],
  [/travel|flight|trip/i, Flight, "#00826a"],
  [/rent|home|house/i, House, "#6a4ce2"],
  [/electric|power/i, Bolt, "#a87300"],
  [/water/i, WaterDrop, "#257de0"],
  [/internet|wifi/i, Wifi, "#00826a"],
  [/phone|mobile/i, PhoneIphone, "#00826a"],
  [/cloth/i, Checkroom, "#c2447c"],
  [/shop|amazon|flipkart|myntra/i, ShoppingBag, "#c2447c"],
];
const byKind: Partial<Record<EntryKind, [Icon, string]>> = {
  transfer: [SwapHoriz, "#5b6b67"],
  adjustment: [Tune, "#5b6b67"],
  cashback: [CardGiftcard, "#008a17"],
  saving: [Savings, "#00826a"],
  withdrawal: [AccountBalance, "#5b6b67"],
};

/** A coloured picture for a category or kind. It repeats the text beside it, so it is hidden from screen readers. */
export function CategoryIcon({ name, kind }: { name: string; kind?: EntryKind }) {
  const match = byName.find(([pattern]) => pattern.test(name));
  const [Picture, color] = (kind && byKind[kind]) ?? (match ? [match[1], match[2]] : [Sell, "#5b6b67"]);
  return (
    <Avatar aria-hidden variant="rounded" sx={{ width: 38, height: 38, bgcolor: color, color: "#fff" }}>
      <Picture fontSize="small" />
    </Avatar>
  );
}
