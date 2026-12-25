import AccountBalance from "@mui/icons-material/AccountBalance";
import BakeryDining from "@mui/icons-material/BakeryDining";
import Bolt from "@mui/icons-material/Bolt";
import Build from "@mui/icons-material/Build";
import CardGiftcard from "@mui/icons-material/CardGiftcard";
import Chair from "@mui/icons-material/Chair";
import Checkroom from "@mui/icons-material/Checkroom";
import ChildCare from "@mui/icons-material/ChildCare";
import ContentCut from "@mui/icons-material/ContentCut";
import Diamond from "@mui/icons-material/Diamond";
import DirectionsBus from "@mui/icons-material/DirectionsBus";
import DirectionsCar from "@mui/icons-material/DirectionsCar";
import FitnessCenter from "@mui/icons-material/FitnessCenter";
import Flight from "@mui/icons-material/Flight";
import Handshake from "@mui/icons-material/Handshake";
import HealthAndSafety from "@mui/icons-material/HealthAndSafety";
import HelpOutline from "@mui/icons-material/HelpOutlined";
import Hotel from "@mui/icons-material/Hotel";
import House from "@mui/icons-material/House";
import Lightbulb from "@mui/icons-material/Lightbulb";
import LocalCafe from "@mui/icons-material/LocalCafe";
import LocalFireDepartment from "@mui/icons-material/LocalFireDepartment";
import LocalGasStation from "@mui/icons-material/LocalGasStation";
import LocalGroceryStore from "@mui/icons-material/LocalGroceryStore";
import LocalParking from "@mui/icons-material/LocalParking";
import MedicalServices from "@mui/icons-material/MedicalServices";
import Movie from "@mui/icons-material/Movie";
import Payments from "@mui/icons-material/Payments";
import Pets from "@mui/icons-material/Pets";
import PhoneIphone from "@mui/icons-material/PhoneIphone";
import RequestQuote from "@mui/icons-material/RequestQuote";
import Restaurant from "@mui/icons-material/Restaurant";
import Savings from "@mui/icons-material/Savings";
import School from "@mui/icons-material/School";
import Sell from "@mui/icons-material/Sell";
import ShoppingBag from "@mui/icons-material/ShoppingBag";
import Subscriptions from "@mui/icons-material/Subscriptions";
import SwapHoriz from "@mui/icons-material/SwapHoriz";
import Tune from "@mui/icons-material/Tune";
import TwoWheeler from "@mui/icons-material/TwoWheeler";
import VolunteerActivism from "@mui/icons-material/VolunteerActivism";
import WaterDrop from "@mui/icons-material/WaterDrop";
import Wifi from "@mui/icons-material/Wifi";
import { Avatar } from "@mui/material";
import type { EntryKind } from "./api";

type Icon = typeof Bolt;

// The first pattern that matches a category's name wins, so new categories often get one too.
const byName: [RegExp, Icon, string][] = [
  [/untracked|unknown/i, HelpOutline, "#5b6b67"],
  [/salary|income|bonus/i, Payments, "#008a17"],
  [/insurance/i, HealthAndSafety, "#257de0"],
  [/loan|\bemi\b/i, AccountBalance, "#6a4ce2"],
  [/lent|borrow|repay/i, Handshake, "#6a4ce2"],
  [/grocer|vegetable|supermarket/i, LocalGroceryStore, "#008a17"],
  [/baker|cake/i, BakeryDining, "#a87300"],
  [/coffee|\btea\b|cafe|snack/i, LocalCafe, "#a87300"],
  [/food|restaurant|dining|\beat/i, Restaurant, "#d9581a"],
  [/boarding|hotel|lodging|\bstay\b|hostel/i, Hotel, "#6a4ce2"],
  [/salon|hair|parlou?r|beauty/i, ContentCut, "#c2447c"],
  [/kid|child|baby|toy/i, ChildCare, "#d9581a"],
  [/medic|doctor|health|hospital|pharma/i, MedicalServices, "#d43a3b"],
  [/fuel|petrol|diesel/i, LocalGasStation, "#d43a3b"],
  [/\bgas\b|lpg|cylinder/i, LocalFireDepartment, "#d9581a"],
  [/parking|\btoll/i, LocalParking, "#257de0"],
  [/bike|scoot/i, TwoWheeler, "#6a4ce2"],
  [/\bbus\b|train|transport|metro|\bcab\b|taxi|\bauto\b/i, DirectionsBus, "#257de0"],
  [/\bcars?\b/i, DirectionsCar, "#257de0"],
  [/travel|flight|trip|holiday|vacation/i, Flight, "#00826a"],
  [/repair|maintenance|service/i, Build, "#5b6b67"],
  [/furniture|furnish|appliance/i, Chair, "#a87300"],
  [/\brent\b|home|house/i, House, "#6a4ce2"],
  [/electric|power/i, Bolt, "#a87300"],
  [/water/i, WaterDrop, "#257de0"],
  [/internet|wi-?fi|broadband/i, Wifi, "#00826a"],
  [/phone|mobile|recharge/i, PhoneIphone, "#00826a"],
  [/utilit|\bbills?\b/i, Lightbulb, "#a87300"],
  [/movie|entertain|cinema|game/i, Movie, "#c2447c"],
  [/subscription|netflix|\bott\b|music/i, Subscriptions, "#d43a3b"],
  [/school|education|course|book|tuition|college/i, School, "#257de0"],
  [/gym|fitness|sport|yoga/i, FitnessCenter, "#d9581a"],
  [/\bpets?\b|\bdog|\bcats?\b/i, Pets, "#a87300"],
  [/gift|donat|charity|temple/i, VolunteerActivism, "#c2447c"],
  [/gold|jewel/i, Diamond, "#a87300"],
  [/\btax|\bfees?\b|charge|fine\b/i, RequestQuote, "#5b6b67"],
  [/cloth|dress|shoe/i, Checkroom, "#c2447c"],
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
