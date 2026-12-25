import { Button, List, ListItem, ListItemText, Paper, Stack, Typography } from "@mui/material";
import { useState } from "react";
import { type Category, useCategories, useChange } from "../api";
import { inOrder, mainCategories } from "../categories";
import { SelectInput, TextInput } from "../fields";
import { FormDialog } from "../FormDialog";
import { CategoryIcon } from "../icons";

const kinds: [Category["kind"], string][] = [["expense", "Expenses"], ["income", "Income"]];

export function Categories() {
  const categories = (useCategories().data ?? []).filter((c) => !c.archived);
  const [open, setOpen] = useState<Category | "new">();
  return (
    <Stack spacing={3}>
      <Stack direction="row" useFlexGap spacing={1} sx={{ alignItems: "center", flexWrap: "wrap" }}>
        <Typography variant="h5" component="h1" sx={{ mr: "auto" }}>Categories</Typography>
        <Button variant="contained" onClick={() => setOpen("new")}>Add category</Button>
      </Stack>
      <Typography color="text.secondary">Put a category inside another, such as Bakery inside Food, and charts show them as one that you can open.</Typography>
      {kinds.map(([kind, title]) => (
        <section key={kind}>
          <Typography variant="h6" component="h2" gutterBottom>{title}</Typography>
          <Paper variant="outlined">
            <List disablePadding>
              {inOrder(categories.filter((c) => c.kind === kind)).map((c) => (
                <ListItem key={c.id} sx={{ gap: 1.5, pl: c.parentId ? 6 : 2, py: 0.75 }}>
                  <CategoryIcon name={c.name} />
                  <ListItemText primary={c.name} />
                  <Button size="small" aria-label={`Move ${c.name}`} onClick={() => setOpen(c)}>Move</Button>
                </ListItem>
              ))}
            </List>
          </Paper>
        </section>
      ))}
      {open && <CategoryDialog category={open === "new" ? undefined : open} categories={categories} onClose={() => setOpen(undefined)} />}
    </Stack>
  );
}

function CategoryDialog({ category, categories, onClose }: { category: Category | undefined; categories: Category[]; onClose: () => void }) {
  const [name, setName] = useState("");
  const [kind, setKind] = useState<string>(category?.kind ?? "expense");
  const [parent, setParent] = useState(String(category?.parentId ?? ""));
  const change = useChange(onClose);
  const hasParts = category !== undefined && categories.some((c) => c.parentId === category.id);
  const choices = mainCategories(categories).filter((c) => c.kind === kind && c.id !== category?.id);
  const save = () => change.mutate(category
    ? { method: "PUT", path: `/categories/${category.id}/parent`, body: { parentId: Number(parent) } }
    : { method: "POST", path: "/categories", body: { name, kind, parentId: Number(parent) } });
  return (
    <FormDialog title={category ? `Move ${category.name}` : "Add category"} onClose={onClose} onSave={save} change={change}>
      {!category && <TextInput required autoFocus label="Name" value={name} onChange={setName} />}
      {!category && <SelectInput label="Kind" value={kind} onChange={(next) => { setKind(next); setParent(""); }} options={[["expense", "Expense"], ["income", "Income"]]} />}
      {hasParts
        ? <Typography>{category.name} has categories inside it, so it cannot go inside another one. Move those out first.</Typography>
        : <SelectInput label="Inside" value={parent} onChange={setParent} options={[["", "Nothing, it is a main category"], ...choices.map((c): [string, string] => [String(c.id), c.name])]} />}
    </FormDialog>
  );
}
