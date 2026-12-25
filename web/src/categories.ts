import type { Category } from "./api";

/** Main categories in order, each followed by its parts. */
export function inOrder(categories: Category[]): Category[] {
  const shown = new Set(categories.map((c) => c.id));
  return categories
    .filter((c) => !c.parentId || !shown.has(c.parentId))
    .flatMap((c) => [c, ...categories.filter((part) => part.parentId === c.id)]);
}

/** The categories that can have parts. */
export const mainCategories = (categories: Category[]) => categories.filter((c) => !c.parentId && !c.archived);

/** How a category's spending divides, or nothing if all of it is in one place. */
export const divisions = <T extends { categoryId: number; within: T[] }>(c: T): T[] =>
  c.within.length === 1 && c.within[0]?.categoryId === c.categoryId ? [] : c.within;
