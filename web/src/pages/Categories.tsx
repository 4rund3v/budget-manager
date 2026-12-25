import { Button, List, ListItem, ListItemText, Paper, Stack, Typography } from "@mui/material";
import { useState } from "react";
import { type Category, useCategories, useChange, useEntries, useRecurring } from "../api";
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
                  <Button size="small" aria-label={`Edit ${c.name}`} onClick={() => setOpen(c)}>Edit</Button>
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
  const [name, setName] = useState(category?.name ?? "");
  const [kind, setKind] = useState<string>(category?.kind ?? "expense");
  const [parent, setParent] = useState(String(category?.parentId ?? ""));
  const [deleting, setDeleting] = useState(false);
  const change = useChange(onClose);
  const hasParts = category !== undefined && categories.some((c) => c.parentId === category.id);
  const choices = mainCategories(categories).filter((c) => c.kind === kind && c.id !== category?.id);
  const save = () => change.mutate(category
    ? { method: "PUT", path: `/categories/${category.id}`, body: { name, parentId: Number(parent) } }
    : { method: "POST", path: "/categories", body: { name, kind, parentId: Number(parent) } });
  if (category && deleting) return <DeleteDialog category={category} categories={categories} onClose={onClose} />;
  return (
    <FormDialog title={category ? `Edit ${category.name}` : "Add category"} onClose={onClose} onSave={save} change={change}
      extra={category && !category.nameIsFixed && !category.isSalary && !hasParts && <Button color="error" sx={{ mr: "auto" }} onClick={() => setDeleting(true)}>Delete</Button>}>
      {category?.nameIsFixed
        ? <Typography variant="body2" color="text.secondary">The app relies on this name, so it cannot be changed.</Typography>
        : <TextInput required autoFocus label="Name" value={name} onChange={setName} />}
      {!category && <SelectInput label="Kind" value={kind} onChange={(next) => { setKind(next); setParent(""); }} options={[["expense", "Expense"], ["income", "Income"]]} />}
      {hasParts
        ? <Typography>{category.name} has categories inside it, so it cannot be deleted or go inside another one. Move those out first.</Typography>
        : <SelectInput label="Inside" help={parent ? undefined : "Empty means it is a main category."} value={parent} onChange={setParent} options={[["", "Nothing, it is a main category"], ...choices.map((c): [string, string] => [String(c.id), c.name])]} />}
    </FormDialog>
  );
}

function DeleteDialog({ category, categories, onClose }: { category: Category; categories: Category[]; onClose: () => void }) {
  const [target, setTarget] = useState("");
  const entries = useEntries(`category=${category.id}`).data;
  const rules = useRecurring().data;
  const change = useChange(onClose);
  if (!entries || !rules) return null;
  const repeating = rules.filter((r) => r.categoryId === category.id).length;
  const count = (n: number, one: string, many: string) => (n === 0 ? [] : [`${n} ${n === 1 ? one : many}`]);
  const uses = [...count(entries.length, "entry", "entries"), ...count(repeating, "recurring item", "recurring items")];
  const choices = inOrder(categories.filter((c) => c.kind === category.kind && !c.isLoan)).filter((c) => c.id !== category.id);
  return (
    <FormDialog title={`Delete ${category.name}?`} saveLabel="Delete" onClose={onClose} change={change}
      onSave={() => change.mutate({ method: "DELETE", path: `/categories/${category.id}${target && `?moveTo=${target}`}` })}>
      <Typography>{uses.length === 0 ? "Nothing uses it." : `It has ${uses.join(" and ")}. Nothing is lost: choose the category to use instead.`}</Typography>
      {uses.length > 0 && <SelectInput required label="Use instead" value={target} onChange={setTarget} options={choices.map((c) => [String(c.id), c.parentId ? `– ${c.name}` : c.name])} />}
    </FormDialog>
  );
}
