package domain

import (
	"cmp"
	"slices"
)

// NameIsFixed reports whether the app itself looks the category up by name.
func (c Category) NameIsFixed() bool {
	return c.IsLoan || (c.Kind == Expense && (c.Name == "Loan repayment" || c.Name == "Untracked"))
}

// CanDelete checks that c can be deleted, with whatever uses it moving to target. A nil
// target means that nothing should be using it.
func (c Category) CanDelete(target *Category, all []Category) error {
	if c.IsSalary || c.NameIsFixed() {
		return ErrCategoryNeeded
	}
	if slices.ContainsFunc(all, func(o Category) bool { return o.ParentID == c.ID }) {
		return ErrCategoryHasParts
	}
	if target != nil && (target.ID == c.ID || target.Kind != c.Kind || target.IsLoan) {
		return ErrCategoryTarget
	}
	return nil
}

// CanJoin checks that c can be part of parent. Groups have one level, so neither a
// category that is part of another nor one that has parts can be put inside a third.
func (c Category) CanJoin(parent Category, all []Category) error {
	hasParts := slices.ContainsFunc(all, func(o Category) bool { return c.ID != 0 && o.ParentID == c.ID })
	if parent.ID == c.ID || parent.Kind != c.Kind || parent.ParentID != 0 || hasParts {
		return ErrCategoryGroup
	}
	return nil
}

// GroupSpending puts the spending of each category inside the one it is part of. What was
// recorded directly on a category that has parts is listed among them. Largest come first.
func GroupSpending(totals []CategoryTotal, categories []Category) []CategoryTotal {
	byID := map[int64]Category{}
	hasParts := map[int64]bool{}
	for _, c := range categories {
		byID[c.ID] = c
		hasParts[c.ParentID] = true
	}
	var grouped []CategoryTotal
	for _, t := range totals {
		group := t
		switch parent := byID[t.CategoryID].ParentID; {
		case parent != 0:
			group = CategoryTotal{CategoryID: parent, Name: byID[parent].Name}
		case t.CategoryID != 0 && hasParts[t.CategoryID]:
			t.Name += ", general"
		default:
			grouped = append(grouped, t)
			continue
		}
		at := slices.IndexFunc(grouped, func(g CategoryTotal) bool { return g.CategoryID == group.CategoryID })
		if at < 0 {
			grouped = append(grouped, CategoryTotal{CategoryID: group.CategoryID, Name: group.Name})
			at = len(grouped) - 1
		}
		grouped[at].Amount += t.Amount
		grouped[at].Within = append(grouped[at].Within, t)
	}
	largestFirst(grouped)
	for _, g := range grouped {
		largestFirst(g.Within)
	}
	return grouped
}

func largestFirst(totals []CategoryTotal) {
	slices.SortFunc(totals, func(a, b CategoryTotal) int {
		return cmp.Or(cmp.Compare(b.Amount, a.Amount), cmp.Compare(a.Name, b.Name))
	})
}
