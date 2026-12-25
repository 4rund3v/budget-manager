package service

import (
	"context"
	"maps"
	"slices"
	"time"

	"budget-manager/internal/domain"
)

// comparedMonths is how many earlier months a month's spending is compared with.
const comparedMonths = 3

// GoalOutlook is a goal with its outlook.
type GoalOutlook struct {
	domain.Goal
	domain.Outlook
}

// Outlooks returns how each goal is doing against its plan and where it is heading.
func (v *Savings) Outlooks(ctx context.Context, s Session) ([]GoalOutlook, error) {
	goals, err := v.store.Goals(ctx, s.LedgerID)
	if err != nil {
		return nil, err
	}
	investments, err := v.store.Investments(ctx, s.LedgerID)
	if err != nil {
		return nil, err
	}
	values, err := v.store.Valuations(ctx, s.LedgerID)
	if err != nil {
		return nil, err
	}
	flows, _, err := v.flows(ctx, s)
	if err != nil {
		return nil, err
	}
	outlooks := make([]GoalOutlook, len(goals))
	for n, g := range goals {
		mine := slices.DeleteFunc(slices.Clone(investments), func(i domain.Investment) bool { return i.GoalID != g.ID })
		outlooks[n] = GoalOutlook{g, g.Outlook(mine, flows, values, v.today())}
	}
	return outlooks, nil
}

// MonthSpending is a month's totals, with how much of the spending was fixed.
type MonthSpending struct {
	domain.MonthTotals
	Fixed domain.Rupees
}

// SpendingInsights compares a month's spending with the months before it.
type SpendingInsights struct {
	// Unfinished means the month is not over, so its totals will still grow.
	Unfinished bool
	Categories []domain.CategoryChange
	Months     []MonthSpending
}

// SpendingInsights returns the insights for a month.
func (l *Ledger) SpendingInsights(ctx context.Context, s Session, month domain.BudgetMonth) (SpendingInsights, error) {
	insights := SpendingInsights{Unfinished: !month.FirstDay().Before(domain.MonthOf(l.today()).FirstDay())}
	var compared [][]domain.CategoryTotal
	for back := comparedMonths; back >= 0; back-- {
		categories, err := l.spending(ctx, s, monthsBefore(month, back))
		if err != nil {
			return insights, err
		}
		compared = append(compared, categories)
	}
	insights.Categories = domain.CompareSpending(compared)

	first := monthsBefore(month, trendMonths-1)
	trend, err := l.store.Trend(ctx, s.LedgerID, first, month)
	if err != nil {
		return insights, err
	}
	fixed, err := l.store.RecurringSpending(ctx, s.LedgerID, first, month)
	if err != nil {
		return insights, err
	}
	for _, t := range trend {
		insights.Months = append(insights.Months, MonthSpending{t, fixed[t.Month]})
	}
	return insights, nil
}

// YearReport summarises a calendar year.
type YearReport struct {
	Totals     domain.Totals
	Categories []domain.CategoryTotal
	Months     []domain.MonthTotals
}

// YearReport summarises a calendar year, up to its last month.
func (l *Ledger) YearReport(ctx context.Context, s Session, year int) (YearReport, error) {
	first, last := domain.BudgetMonth{Year: year, Month: time.January}, domain.BudgetMonth{Year: year, Month: time.December}
	var report YearReport
	var err error
	if report.Months, err = l.store.Trend(ctx, s.LedgerID, first, last); err != nil {
		return report, err
	}
	totals := map[int64]domain.CategoryTotal{}
	for _, m := range report.Months {
		report.Totals.Income += m.Income
		report.Totals.Expense += m.Expense
		report.Totals.Saved += m.Saved
		categories, err := l.store.SpendingByCategory(ctx, s.LedgerID, m.Month)
		if err != nil {
			return report, err
		}
		for _, c := range categories {
			c.Amount += totals[c.CategoryID].Amount
			totals[c.CategoryID] = c
		}
	}
	report.Categories, err = l.group(ctx, s, slices.Collect(maps.Values(totals)))
	return report, err
}

func monthsBefore(month domain.BudgetMonth, months int) domain.BudgetMonth {
	return domain.MonthOf(month.FirstDay().AddDate(0, -months, 0))
}
