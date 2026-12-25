package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"budget-manager/internal/domain"
	"budget-manager/internal/postgres/models"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
)

// CreateEntry stores an entry and returns its ID. Repeating a client key returns the
// first entry's ID, so a retried request is stored once.
func (s *Store) CreateEntry(ctx context.Context, ledgerID, userID int64, e domain.EntryRecord) (int64, error) {
	row := models.Entry{LedgerID: ledgerID, CreatedBy: userID, ClientKey: e.ClientKey}
	applyEntry(&row, e)
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		conflict := []string{models.EntryColumns.LedgerID, models.EntryColumns.ClientKey}
		if err := row.Upsert(ctx, tx, false, conflict, boil.None(), boil.Infer()); err != nil {
			return err
		}
		if row.ID != 0 {
			return audit(ctx, tx, userID, "create", nil, &row)
		}
		// The key already exists, so nothing was inserted.
		existing, err := models.Entries(
			models.EntryWhere.LedgerID.EQ(ledgerID),
			models.EntryWhere.ClientKey.EQ(e.ClientKey),
		).One(ctx, tx)
		if err != nil {
			return err
		}
		row.ID = existing.ID
		return nil
	})
	return row.ID, err
}

// UpdateEntry replaces an entry and records the old and new versions.
func (s *Store) UpdateEntry(ctx context.Context, ledgerID, userID int64, e domain.EntryRecord) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		row, err := lockEntry(ctx, tx, ledgerID, e.ID)
		if err != nil {
			return err
		}
		before := *row
		applyEntry(row, e)
		if _, err := row.Update(ctx, tx, boil.Infer()); err != nil {
			return err
		}
		return audit(ctx, tx, userID, "update", &before, row)
	})
}

// DeleteEntry removes an entry and keeps a copy in the audit log.
func (s *Store) DeleteEntry(ctx context.Context, ledgerID, userID, entryID int64) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		row, err := lockEntry(ctx, tx, ledgerID, entryID)
		if err != nil {
			return err
		}
		if _, err := row.Delete(ctx, tx); err != nil {
			return err
		}
		return audit(ctx, tx, userID, "delete", row, nil)
	})
}

// Entries lists the entries that match a filter, newest first. A category includes its parts.
func (s *Store) Entries(ctx context.Context, ledgerID int64, f domain.EntryFilter) ([]domain.EntryRecord, error) {
	query := []qm.QueryMod{models.EntryWhere.LedgerID.EQ(ledgerID)}
	if f.From != (domain.BudgetMonth{}) {
		query = append(query, models.EntryWhere.BudgetMonth.GTE(f.From.FirstDay()))
	}
	if f.To != (domain.BudgetMonth{}) {
		query = append(query, models.EntryWhere.BudgetMonth.LTE(f.To.FirstDay()))
	}
	if f.CategoryID != 0 {
		parts, err := models.Categories(
			models.CategoryWhere.LedgerID.EQ(ledgerID), models.CategoryWhere.ParentID.EQ(null.Int64From(f.CategoryID)),
		).All(ctx, s.db)
		if err != nil {
			return nil, err
		}
		ids := []int64{f.CategoryID}
		for _, p := range parts {
			ids = append(ids, p.ID)
		}
		query = append(query, models.EntryWhere.CategoryID.IN(ids))
	}
	if f.PersonID != 0 {
		query = append(query, models.EntryWhere.PersonID.EQ(null.Int64From(f.PersonID)))
	}
	if f.EventID != 0 {
		query = append(query, models.EntryWhere.EventID.EQ(null.Int64From(f.EventID)))
	}
	if f.InvestmentID != 0 {
		query = append(query, models.EntryWhere.InvestmentID.EQ(null.Int64From(f.InvestmentID)))
	}
	if f.LoanID != 0 {
		query = append(query, models.EntryWhere.LoanID.EQ(null.Int64From(f.LoanID)))
	}
	return s.entries(ctx, query...)
}

// AccountEntriesSince lists entries paid from an account after a date.
func (s *Store) AccountEntriesSince(ctx context.Context, ledgerID, accountID int64, after time.Time) ([]domain.EntryRecord, error) {
	return s.entries(ctx,
		models.EntryWhere.LedgerID.EQ(ledgerID),
		models.EntryWhere.AccountID.EQ(accountID),
		models.EntryWhere.OccurredOn.GT(after),
	)
}

func (s *Store) entries(ctx context.Context, query ...qm.QueryMod) ([]domain.EntryRecord, error) {
	rows, err := models.Entries(append(query, qm.OrderBy("occurred_on DESC, id DESC"))...).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	entries := make([]domain.EntryRecord, len(rows))
	for i, r := range rows {
		entries[i] = toEntry(r)
	}
	return entries, nil
}

func lockEntry(ctx context.Context, tx *sql.Tx, ledgerID, entryID int64) (*models.Entry, error) {
	return models.Entries(
		models.EntryWhere.LedgerID.EQ(ledgerID),
		models.EntryWhere.ID.EQ(entryID),
		qm.For("UPDATE"),
	).One(ctx, tx)
}

// applyEntry copies the editable fields. The owner, creator and client key never change.
func applyEntry(row *models.Entry, e domain.EntryRecord) {
	row.Kind = string(e.Kind)
	row.Amount = int64(e.Amount)
	row.AccountID = e.AccountID
	row.ToAccountID = null.NewInt64(e.ToAccountID, e.ToAccountID != 0)
	row.CategoryID = null.NewInt64(e.CategoryID, e.CategoryID != 0)
	row.PaymentMethod = e.PaymentMethod
	row.OccurredOn = e.OccurredOn
	row.BudgetMonth = e.BudgetMonth.FirstDay()
	row.InvestmentID = null.NewInt64(e.InvestmentID, e.InvestmentID != 0)
	row.LoanID = null.NewInt64(e.LoanID, e.LoanID != 0)
	row.Note = e.Note
	row.PersonID = null.NewInt64(e.PersonID, e.PersonID != 0)
	row.EventID = null.NewInt64(e.EventID, e.EventID != 0)
}

func toEntry(r *models.Entry) domain.EntryRecord {
	return domain.EntryRecord{
		Entry: domain.Entry{
			Kind:         domain.EntryKind(r.Kind),
			Amount:       domain.Rupees(r.Amount),
			AccountID:    r.AccountID,
			ToAccountID:  r.ToAccountID.Int64,
			CategoryID:   r.CategoryID.Int64,
			InvestmentID: r.InvestmentID.Int64,
			LoanID:       r.LoanID.Int64,
		},
		ID:            r.ID,
		PaymentMethod: r.PaymentMethod,
		OccurredOn:    r.OccurredOn,
		BudgetMonth:   domain.MonthOf(r.BudgetMonth),
		Note:          r.Note,
		ClientKey:     r.ClientKey,
		PersonID:      r.PersonID.Int64,
		EventID:       r.EventID.Int64,
	}
}

// audit records a change. before is nil for a new entry, and after is nil for a deleted one.
func audit(ctx context.Context, tx *sql.Tx, userID int64, action string, before, after *models.Entry) error {
	row := models.AuditLog{UserID: userID, Action: action}
	for _, version := range []struct {
		entry  *models.Entry
		target *null.JSON
	}{{before, &row.Before}, {after, &row.After}} {
		if version.entry == nil {
			continue
		}
		data, err := json.Marshal(version.entry)
		if err != nil {
			return err
		}
		*version.target = null.JSONFrom(data)
		row.LedgerID, row.EntryID = version.entry.LedgerID, version.entry.ID
	}
	return row.Insert(ctx, tx, boil.Infer())
}
