import { Alert, Button, Paper, Stack, TextField, Typography } from "@mui/material";
import { useState } from "react";
import { errorText, useChange } from "../api";

export function Login() {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const login = useChange();
  return (
    <Paper component="form" variant="outlined" sx={{ p: 3, mx: "auto", mt: 8, maxWidth: 360 }}
      onSubmit={(e) => { e.preventDefault(); login.mutate({ method: "POST", path: "/login", body: { username, password } }); }}>
      <Stack spacing={2}>
        <Typography variant="h5" component="h1">Budget Manager</Typography>
        <TextField required autoFocus label="Username" value={username} onChange={(e) => setUsername(e.target.value)}
          slotProps={{ htmlInput: { autoComplete: "username", autoCapitalize: "none" } }} />
        <TextField required type="password" label="Password" value={password} onChange={(e) => setPassword(e.target.value)}
          slotProps={{ htmlInput: { autoComplete: "current-password" } }} />
        {login.error && <Alert severity="error">{errorText(login.error)}</Alert>}
        <Button type="submit" variant="contained" size="large" loading={login.isPending}>Log in</Button>
      </Stack>
    </Paper>
  );
}
