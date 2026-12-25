package postgres

import (
	"context"

	"budget-manager/internal/domain"
	"budget-manager/internal/postgres/models"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
)

// SpendingByCategory returns a month's expenses less cashback, largest first.
func (s *Store) SpendingByCategory(ctx context.Context, ledgerID int64, month domain.BudgetMonth) ([]domain.CategoryTotal, error) {
	rows, err := models.CategorySpendings(
		models.CategorySpendingWhere.LedgerID.EQ(null.Int64From(ledgerID)),
		models.CategorySpendingWhere.BudgetMonth.EQ(null.TimeFrom(month.FirstDay())),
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

// Trend returns totals for each month from first to last, including empty months.
func (s *Store) Trend(ctx context.Context, ledgerID int64, first, last domain.BudgetMonth) ([]domain.MonthTotals, error) {
	rows, err := models.MonthlyTotals(
		models.MonthlyTotalWhere.LedgerID.EQ(null.Int64From(ledgerID)),
		models.MonthlyTotalWhere.BudgetMonth.GTE(null.TimeFrom(first.FirstDay())),
		models.MonthlyTotalWhere.BudgetMonth.LTE(null.TimeFrom(last.FirstDay())),
	).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	found := make(map[domain.BudgetMonth]domain.Totals, len(rows))
	for _, r := range rows {
		found[domain.MonthOf(r.BudgetMonth.Time)] = domain.Totals{
			Income: domain.Rupees(r.Income.Int64), Expense: domain.Rupees(r.Expense.Int64),
			Saved: domain.Rupees(r.Saved.Int64),
		}
	}
	var trend []domain.MonthTotals
	for m := first; !m.FirstDay().After(last.FirstDay()); m = m.Next() {
		trend = append(trend, domain.MonthTotals{Month: m, Totals: found[m]})
	}
	return trend, nil
}

// RecurringSpending returns each month's spending that came from recurring items.
func (s *Store) RecurringSpending(ctx context.Context, ledgerID int64, first, last domain.BudgetMonth) (map[domain.BudgetMonth]domain.Rupees, error) {
	rows, err := models.RecurringSpendings(
		models.RecurringSpendingWhere.LedgerID.EQ(null.Int64From(ledgerID)),
		models.RecurringSpendingWhere.BudgetMonth.GTE(null.TimeFrom(first.FirstDay())),
		models.RecurringSpendingWhere.BudgetMonth.LTE(null.TimeFrom(last.FirstDay())),
	).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	spending := make(map[domain.BudgetMonth]domain.Rupees, len(rows))
	for _, r := range rows {
		spending[domain.MonthOf(r.BudgetMonth.Time)] = domain.Rupees(r.Amount.Int64)
	}
	return spending, nil
}
