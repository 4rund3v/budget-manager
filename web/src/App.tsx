import AccountBalance from "@mui/icons-material/AccountBalance";
import AccountBalanceWallet from "@mui/icons-material/AccountBalanceWallet";
import Add from "@mui/icons-material/Add";
import Category from "@mui/icons-material/Category";
import Celebration from "@mui/icons-material/Celebration";
import Description from "@mui/icons-material/Description";
import Flag from "@mui/icons-material/Flag";
import HomeIcon from "@mui/icons-material/Home";
import InsightsIcon from "@mui/icons-material/Insights";
import Logout from "@mui/icons-material/Logout";
import MoreHoriz from "@mui/icons-material/MoreHoriz";
import PeopleIcon from "@mui/icons-material/People";
import ReceiptLong from "@mui/icons-material/ReceiptLong";
import Repeat from "@mui/icons-material/Repeat";
import TrendingUp from "@mui/icons-material/TrendingUp";
import {
  Alert, BottomNavigation, BottomNavigationAction, Box, Button, Drawer, Fab, LinearProgress, List, ListItemButton, ListItemIcon,
  ListItemText, Paper, Typography, useMediaQuery, useTheme,
} from "@mui/material";
import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import { Link, Navigate, Route, Routes, useLocation } from "react-router";
import { ApiError, type EntryKind, errorText, request, useAccounts } from "./api";
import { EntryForm } from "./EntryForm";
import { Accounts } from "./pages/Accounts";
import { Categories } from "./pages/Categories";
import { Entries } from "./pages/Entries";
import { EventPage, Events } from "./pages/Events";
import { Goals } from "./pages/Goals";
import { Home } from "./pages/Home";
import { Insights } from "./pages/Insights";
import { InvestmentPage } from "./pages/InvestmentPage";
import { Investments } from "./pages/Investments";
import { Loans } from "./pages/Loans";
import { Login } from "./pages/Login";
import { People, PersonPage } from "./pages/People";
import { Recurring } from "./pages/Recurring";
import { Reports } from "./pages/Reports";

const sidebarWidth = 240;
const pages: [string, string, typeof Add][] = [
  ["/", "Home", HomeIcon], ["/entries", "Entries", ReceiptLong], ["/accounts", "Accounts", AccountBalanceWallet],
  ["/investments", "Investments", TrendingUp], ["/goals", "Goals", Flag],
  ["/insights", "Insights", InsightsIcon], ["/reports", "Reports", Description], ["/loans", "Loans", AccountBalance],
  ["/people", "People", PeopleIcon], ["/events", "Events", Celebration], ["/recurring", "Recurring", Repeat],
  ["/categories", "Categories", Category],
];
// A phone has room for these, and the rest are under More.
const phonePages = 4;
const widePages = ["/", "/goals", "/investments", "/insights"];

export function App() {
  const accounts = useAccounts();
  const [adding, setAdding] = useState<EntryKind>();
  const { pathname } = useLocation();
  const client = useQueryClient();
  const theme = useTheme();
  const desktop = useMediaQuery(theme.breakpoints.up("md"));
  const ready = (accounts.data?.length ?? 0) > 0;

  // "N" opens the form from anywhere, unless something is being typed or a dialog is open.
  useEffect(() => {
    const open = (e: KeyboardEvent) => {
      const typing = e.target instanceof HTMLElement && e.target.closest("input, textarea, [role=combobox], [role=dialog]");
      if (e.key !== "n" || e.ctrlKey || e.metaKey || e.altKey || typing || !ready) return;
      e.preventDefault();
      setAdding("expense");
    };
    window.addEventListener("keydown", open);
    return () => window.removeEventListener("keydown", open);
  }, [ready]);

  if (accounts.isPending) return <LinearProgress aria-label="Loading" />;
  if (accounts.error instanceof ApiError && accounts.error.status === 401) return <Login />;

  // "/people/3" belongs to People.
  const section = `/${pathname.split("/")[1] ?? ""}`;
  const logOut = async () => {
    await request("POST", "/logout");
    // Drops one person's finances before anyone else logs in on this device.
    await client.resetQueries();
  };
  return (
    <Box sx={{ display: "flex" }}>
      {desktop && <Sidebar section={section} canAdd={ready} onAdd={() => setAdding("expense")} onLogOut={() => void logOut()} />}
      <Box component="main" sx={{ flex: 1, minWidth: 0, px: { xs: 2, md: 4 }, pt: { xs: 2, md: 4 }, pb: { xs: 20, md: 6 } }}>
        <Box sx={{ maxWidth: widePages.includes(section) ? 1200 : 820, mx: "auto" }}>
          {accounts.error && <Alert severity="error" sx={{ mb: 2 }}>{errorText(accounts.error)}</Alert>}
          {accounts.data?.length === 0 && section !== "/accounts" && (
            <Alert severity="info" sx={{ mb: 3 }} action={<Button color="inherit" component={Link} to="/accounts">Add accounts</Button>}>
              Start by adding your bank account, cards and cash.
            </Alert>
          )}
          <Routes>
            <Route path="/" element={<Home onAdd={setAdding} />} />
            <Route path="/entries" element={<Entries />} />
            <Route path="/accounts" element={<Accounts />} />
            <Route path="/goals" element={<Goals />} />
            <Route path="/investments" element={<Investments />} />
            <Route path="/investments/:id" element={<InvestmentPage />} />
            <Route path="/categories" element={<Categories />} />
            <Route path="/insights" element={<Insights />} />
            <Route path="/reports" element={<Reports />} />
            <Route path="/loans" element={<Loans />} />
            <Route path="/people" element={<People />} />
            <Route path="/people/:id" element={<PersonPage />} />
            <Route path="/events" element={<Events />} />
            <Route path="/events/:id" element={<EventPage />} />
            <Route path="/recurring" element={<Recurring />} />
            <Route path="*" element={<Navigate to="/" replace />} />
          </Routes>
        </Box>
      </Box>
      {!desktop && <PhoneNav section={section} onLogOut={() => void logOut()} />}
      {!desktop && ready && (
        <Fab color="primary" aria-label="Add entry" onClick={() => setAdding("expense")}
          sx={{ displayPrint: "none", position: "fixed", right: 20, bottom: "calc(76px + env(safe-area-inset-bottom))" }}>
          <Add />
        </Fab>
      )}
      {adding && <EntryForm preset={{ kind: adding }} onClose={() => setAdding(undefined)} />}
    </Box>
  );
}

function Sidebar({ section, canAdd, onAdd, onLogOut }: { section: string; canAdd: boolean; onAdd: () => void; onLogOut: () => void }) {
  return (
    <Box component="nav" aria-label="Main" sx={{
      width: sidebarWidth, flexShrink: 0, height: "100vh", position: "sticky", top: 0, p: 2, display: "flex", displayPrint: "none", flexDirection: "column", overflowY: "auto",
      bgcolor: "#0a3a34", color: "#fff", "& .MuiListItemIcon-root": { color: "inherit", minWidth: 40 },
      "& .MuiListItemButton-root:hover": { bgcolor: "rgb(255 255 255 / 8%)" },
      "& .Mui-selected, & .Mui-selected:hover": { bgcolor: "rgb(255 255 255 / 16%) !important" },
    }}>
      <Typography sx={{ fontWeight: 750, fontSize: "1.15rem", px: 1, py: 1 }}>₹ Budget Manager</Typography>
      <Button variant="contained" startIcon={<Add />} disabled={!canAdd} onClick={onAdd} title="Shortcut: N"
        sx={{ my: 2, py: 1.1, bgcolor: "#8fe3d2", color: "#06302a", "&:hover": { bgcolor: "#a9ecde" }, "&.Mui-disabled": { bgcolor: "rgb(255 255 255 / 12%)", color: "rgb(255 255 255 / 50%)" } }}>
        Add entry
      </Button>
      <List disablePadding>
        {pages.map(([path, label, Icon]) => (
          <ListItemButton key={path} component={Link} to={path} selected={section === path} aria-current={section === path ? "page" : undefined} sx={{ py: 0.75 }}>
            <ListItemIcon><Icon /></ListItemIcon><ListItemText primary={label} />
          </ListItemButton>
        ))}
      </List>
      <Button color="inherit" startIcon={<Logout />} onClick={onLogOut} sx={{ mt: "auto", justifyContent: "start" }}>Log out</Button>
    </Box>
  );
}

function PhoneNav({ section, onLogOut }: { section: string; onLogOut: () => void }) {
  const [open, setOpen] = useState(false);
  const main = pages.slice(0, phonePages);
  return (
    <>
      <Paper component="nav" aria-label="Main" elevation={3} square sx={{ displayPrint: "none", position: "fixed", insetInline: 0, bottom: 0, pb: "env(safe-area-inset-bottom)", zIndex: 1 }}>
        <BottomNavigation showLabels value={main.some(([path]) => path === section) ? section : "more"} sx={{ "& .MuiBottomNavigationAction-root": { minWidth: 0, px: 0.5 } }}>
          {main.map(([path, label, Icon]) => <BottomNavigationAction key={path} label={label} value={path} icon={<Icon />} component={Link} to={path} />)}
          <BottomNavigationAction label="More" value="more" icon={<MoreHoriz />} onClick={() => setOpen(true)} />
        </BottomNavigation>
      </Paper>
      <Drawer anchor="bottom" open={open} onClose={() => setOpen(false)}>
        <List sx={{ pb: "env(safe-area-inset-bottom)" }}>
          {pages.slice(phonePages).map(([path, label, Icon]) => (
            <ListItemButton key={path} component={Link} to={path} selected={section === path} onClick={() => setOpen(false)}>
              <ListItemIcon><Icon /></ListItemIcon><ListItemText primary={label} />
            </ListItemButton>
          ))}
          <ListItemButton onClick={onLogOut}><ListItemIcon><Logout /></ListItemIcon><ListItemText primary="Log out" /></ListItemButton>
        </List>
      </Drawer>
    </>
  );
}
