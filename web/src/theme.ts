import { createTheme } from "@mui/material";

const card = { border: 0, boxShadow: "0 1px 2px rgb(16 40 34 / 8%), 0 4px 16px rgb(16 40 34 / 6%)" };

export const theme = createTheme({
  cssVariables: true,
  shape: { borderRadius: 12 },
  typography: {
    fontFamily: "'Inter Variable', system-ui, sans-serif",
    button: { textTransform: "none", fontWeight: 600 },
    h5: { fontWeight: 700, letterSpacing: "-0.02em" },
    h6: { fontWeight: 650, fontSize: "1.05rem" },
  },
  colorSchemes: {
    light: { palette: { primary: { main: "#0b6b5d" }, background: { default: "#eef3f1", paper: "#ffffff" } } },
    dark: { palette: { primary: { main: "#5cc9b5" }, background: { default: "#0e1614", paper: "#18221f" } } },
  },
  components: {
    MuiPaper: { styleOverrides: { outlined: card, root: { backgroundImage: "none" } } },
    MuiListItemButton: { styleOverrides: { root: { borderRadius: 10 } } },
    MuiLinearProgress: { styleOverrides: { root: { borderRadius: 4, height: 6 }, bar: { borderRadius: 4 } } },
    MuiButton: { defaultProps: { disableElevation: true } },
  },
});
