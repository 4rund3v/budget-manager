package postgres

import (
	"context"

	"budget-manager/internal/domain"
	"budget-manager/internal/postgres/models"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
)

// CreateAccount adds an account and returns its ID.
func (s *Store) CreateAccount(ctx context.Context, ledgerID int64, a domain.Account) (int64, error) {
	row := models.Account{
		LedgerID:       ledgerID,
		Name:           a.Name,
		Type:           a.Type,
		OpeningBalance: int64(a.OpeningBalance),
		OpenedOn:       a.OpenedOn,
		StatementDay:   null.Int16FromPtr(a.StatementDay),
		DueDay:         null.Int16FromPtr(a.DueDay),
	}
	err := row.Insert(ctx, s.db, boil.Infer())
	return row.ID, translate(err)
}

// Accounts lists accounts with their current balances.
func (s *Store) Accounts(ctx context.Context, ledgerID int64) ([]domain.Account, error) {
	rows, err := models.Accounts(
		models.AccountWhere.LedgerID.EQ(ledgerID),
		qm.OrderBy("archived, type, name"),
	).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	balanceRows, err := models.AccountBalances(
		models.AccountBalanceWhere.LedgerID.EQ(null.Int64From(ledgerID)),
	).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	balances := make(map[int64]domain.Rupees, len(balanceRows))
	for _, b := range balanceRows {
		balances[b.AccountID.Int64] = domain.Rupees(b.Balance.Int64)
	}
	accounts := make([]domain.Account, len(rows))
	for i, r := range rows {
		accounts[i] = domain.Account{
			ID:             r.ID,
			Name:           r.Name,
			Type:           r.Type,
			OpeningBalance: domain.Rupees(r.OpeningBalance),
			OpenedOn:       r.OpenedOn,
			StatementDay:   r.StatementDay.Ptr(),
			DueDay:         r.DueDay.Ptr(),
			Archived:       r.Archived,
			Balance:        balances[r.ID],
		}
	}
	return accounts, nil
}

// CreateCategory adds a category and returns its ID.
func (s *Store) CreateCategory(ctx context.Context, ledgerID int64, c domain.Category) (int64, error) {
	row := models.Category{LedgerID: ledgerID, ParentID: null.NewInt64(c.ParentID, c.ParentID != 0), Name: c.Name, Kind: string(c.Kind), IsSalary: c.IsSalary, IsLoan: c.IsLoan}
	err := row.Insert(ctx, s.db, boil.Infer())
	return row.ID, translate(err)
}

// SetCategoryParent makes a category part of another one, or of none if parentID is zero.
func (s *Store) SetCategoryParent(ctx context.Context, ledgerID, id, parentID int64) error {
	changed, err := models.Categories(
		models.CategoryWhere.LedgerID.EQ(ledgerID), models.CategoryWhere.ID.EQ(id),
	).UpdateAll(ctx, s.db, models.M{models.CategoryColumns.ParentID: null.NewInt64(parentID, parentID != 0)})
	return requireChange(changed, translate(err))
}

// Categories lists the categories of a ledger.
func (s *Store) Categories(ctx context.Context, ledgerID int64) ([]domain.Category, error) {
	rows, err := models.Categories(
		models.CategoryWhere.LedgerID.EQ(ledgerID),
		qm.OrderBy("archived, kind, name"),
	).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	categories := make([]domain.Category, len(rows))
	for i, r := range rows {
		categories[i] = domain.Category{
			ID: r.ID, ParentID: r.ParentID.Int64, Name: r.Name, Kind: domain.EntryKind(r.Kind), IsSalary: r.IsSalary, IsLoan: r.IsLoan, Archived: r.Archived,
		}
	}
	return categories, nil
}
