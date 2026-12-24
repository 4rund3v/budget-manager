package postgres

import (
	"context"

	"budget-manager/internal/domain"
	"budget-manager/internal/postgres/models"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
)

// UpdateAccount changes an account's name, card days and archived state.
func (s *Store) UpdateAccount(ctx context.Context, ledgerID int64, a domain.Account) error {
	changed, err := models.Accounts(
		models.AccountWhere.LedgerID.EQ(ledgerID), models.AccountWhere.ID.EQ(a.ID),
	).UpdateAll(ctx, s.db, models.M{
		models.AccountColumns.Name:         a.Name,
		models.AccountColumns.StatementDay: null.Int16FromPtr(a.StatementDay),
		models.AccountColumns.DueDay:       null.Int16FromPtr(a.DueDay),
		models.AccountColumns.Archived:     a.Archived,
	})
	return requireChange(changed, err)
}

// CreatePerson adds a person and returns their ID.
func (s *Store) CreatePerson(ctx context.Context, ledgerID int64, p domain.Person) (int64, error) {
	row := models.Person{LedgerID: ledgerID, Name: p.Name, OpeningBalance: int64(p.OpeningBalance)}
	err := row.Insert(ctx, s.db, boil.Infer())
	return row.ID, translate(err)
}

// UpdatePerson changes a person's name and opening balance.
func (s *Store) UpdatePerson(ctx context.Context, ledgerID int64, p domain.Person) error {
	changed, err := models.People(
		models.PersonWhere.LedgerID.EQ(ledgerID), models.PersonWhere.ID.EQ(p.ID),
	).UpdateAll(ctx, s.db, models.M{
		models.PersonColumns.Name:           p.Name,
		models.PersonColumns.OpeningBalance: int64(p.OpeningBalance),
	})
	return requireChange(changed, err)
}

// People lists people with what they owe.
func (s *Store) People(ctx context.Context, ledgerID int64) ([]domain.Person, error) {
	rows, err := models.People(models.PersonWhere.LedgerID.EQ(ledgerID), qm.OrderBy("name")).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	balanceRows, err := models.PersonBalances(
		models.PersonBalanceWhere.LedgerID.EQ(null.Int64From(ledgerID)),
	).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	balances := make(map[int64]domain.Rupees, len(balanceRows))
	for _, b := range balanceRows {
		balances[b.PersonID.Int64] = domain.Rupees(b.Balance.Int64)
	}
	people := make([]domain.Person, len(rows))
	for i, r := range rows {
		people[i] = domain.Person{
			ID: r.ID, Name: r.Name, OpeningBalance: domain.Rupees(r.OpeningBalance), Balance: balances[r.ID],
		}
	}
	return people, nil
}

// CreateEvent adds an event and returns its ID.
func (s *Store) CreateEvent(ctx context.Context, ledgerID int64, e domain.Event) (int64, error) {
	row := models.Event{LedgerID: ledgerID, Name: e.Name, StartsOn: e.StartsOn, EndsOn: null.TimeFromPtr(e.EndsOn)}
	err := row.Insert(ctx, s.db, boil.Infer())
	return row.ID, translate(err)
}

// UpdateEvent changes an event's name and dates.
func (s *Store) UpdateEvent(ctx context.Context, ledgerID int64, e domain.Event) error {
	changed, err := models.Events(
		models.EventWhere.LedgerID.EQ(ledgerID), models.EventWhere.ID.EQ(e.ID),
	).UpdateAll(ctx, s.db, models.M{
		models.EventColumns.Name:     e.Name,
		models.EventColumns.StartsOn: e.StartsOn,
		models.EventColumns.EndsOn:   null.TimeFromPtr(e.EndsOn),
	})
	return requireChange(changed, err)
}

// Events lists events with their totals, latest first.
func (s *Store) Events(ctx context.Context, ledgerID int64) ([]domain.Event, error) {
	rows, err := models.Events(
		models.EventWhere.LedgerID.EQ(ledgerID), qm.OrderBy("starts_on DESC, id DESC"),
	).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	totalRows, err := models.EventTotals(
		models.EventTotalWhere.LedgerID.EQ(null.Int64From(ledgerID)),
	).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	totals := make(map[int64]domain.Totals, len(totalRows))
	for _, t := range totalRows {
		totals[t.EventID.Int64] = domain.Totals{
			Income: domain.Rupees(t.Income.Int64), Expense: domain.Rupees(t.Expense.Int64),
		}
	}
	events := make([]domain.Event, len(rows))
	for i, r := range rows {
		events[i] = domain.Event{
			ID: r.ID, Name: r.Name, StartsOn: r.StartsOn, EndsOn: r.EndsOn.Ptr(), Totals: totals[r.ID],
		}
	}
	return events, nil
}

// EventSpending returns an event's expenses less cashback by category, largest first.
func (s *Store) EventSpending(ctx context.Context, ledgerID, eventID int64) ([]domain.CategoryTotal, error) {
	rows, err := models.EventSpendings(
		models.EventSpendingWhere.LedgerID.EQ(null.Int64From(ledgerID)),
		models.EventSpendingWhere.EventID.EQ(null.Int64From(eventID)),
		qm.OrderBy("amount DESC, name"),
	).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	totals := make([]domain.CategoryTotal, len(rows))
	for i, r := range rows {
		totals[i] = domain.CategoryTotal{
			CategoryID: r.CategoryID.Int64, Name: r.Name.String, Amount: domain.Rupees(r.Amount.Int64),
		}
	}
	return totals, nil
}

func requireChange(changed int64, err error) error {
	if err == nil && changed == 0 {
		return domain.ErrNotFound
	}
	return translate(err)
}
