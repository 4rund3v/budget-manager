package postgres

import (
	"context"
	"errors"

	"budget-manager/internal/domain"
	"budget-manager/internal/postgres/models"

	"github.com/aarondl/null/v8"
	"github.com/aarondl/sqlboiler/v4/boil"
	"github.com/aarondl/sqlboiler/v4/queries/qm"
)

// CreateGoal adds a goal and returns its ID.
func (s *Store) CreateGoal(ctx context.Context, ledgerID int64, g domain.Goal) (int64, error) {
	row := models.Goal{
		LedgerID: ledgerID, PersonID: null.NewInt64(g.PersonID, g.PersonID != 0), Name: g.Name, TargetAmount: null.NewInt64(int64(g.TargetAmount), g.TargetAmount != 0),
		TargetDate: null.TimeFromPtr(g.TargetDate), Frequency: null.NewString(g.Frequency, g.Frequency != ""),
	}
	err := row.Insert(ctx, s.db, boil.Infer())
	return row.ID, translate(err)
}

// UpdateGoal changes a goal's details. Its targets stay the same.
func (s *Store) UpdateGoal(ctx context.Context, ledgerID int64, g domain.Goal) error {
	changed, err := models.Goals(
		models.GoalWhere.LedgerID.EQ(ledgerID), models.GoalWhere.ID.EQ(g.ID),
	).UpdateAll(ctx, s.db, models.M{
		models.GoalColumns.PersonID:     null.NewInt64(g.PersonID, g.PersonID != 0),
		models.GoalColumns.Name:         g.Name,
		models.GoalColumns.TargetAmount: null.NewInt64(int64(g.TargetAmount), g.TargetAmount != 0),
		models.GoalColumns.TargetDate:   null.TimeFromPtr(g.TargetDate),
		models.GoalColumns.Frequency:    null.NewString(g.Frequency, g.Frequency != ""),
	})
	return requireChange(changed, translate(err))
}

// Goals lists goals with their targets.
func (s *Store) Goals(ctx context.Context, ledgerID int64) ([]domain.Goal, error) {
	rows, err := models.Goals(models.GoalWhere.LedgerID.EQ(ledgerID), qm.OrderBy("name")).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	targetRows, err := models.GoalTargets(
		models.GoalTargetWhere.LedgerID.EQ(ledgerID), qm.OrderBy("starts_on, once"),
	).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	targets := map[int64][]domain.Target{}
	for _, t := range targetRows {
		targets[t.GoalID] = append(targets[t.GoalID], domain.Target{StartsOn: t.StartsOn, Once: t.Once, Amount: domain.Rupees(t.Amount)})
	}
	goals := make([]domain.Goal, len(rows))
	for i, r := range rows {
		goals[i] = domain.Goal{
			ID: r.ID, PersonID: r.PersonID.Int64, Name: r.Name, TargetAmount: domain.Rupees(r.TargetAmount.Int64),
			TargetDate: r.TargetDate.Ptr(), Frequency: r.Frequency.String, Targets: targets[r.ID],
		}
	}
	return goals, nil
}

// SetTarget sets a goal's planned amount for a period, replacing an earlier choice.
func (s *Store) SetTarget(ctx context.Context, ledgerID, goalID int64, t domain.Target) error {
	row := models.GoalTarget{LedgerID: ledgerID, GoalID: goalID, StartsOn: t.StartsOn, Once: t.Once, Amount: int64(t.Amount)}
	c := models.GoalTargetColumns
	key := []string{c.LedgerID, c.GoalID, c.StartsOn, c.Once}
	return translate(row.Upsert(ctx, s.db, true, key, boil.Whitelist(c.Amount), boil.Infer()))
}

// CreateInvestment adds an investment and returns its ID.
func (s *Store) CreateInvestment(ctx context.Context, ledgerID int64, i domain.Investment) (int64, error) {
	row := models.Investment{
		LedgerID: ledgerID, GoalID: i.GoalID, Name: i.Name, Platform: i.Platform, OpenedOn: i.OpenedOn,
		OpeningInvested: int64(i.OpeningInvested), OpeningValue: int64(i.OpeningValue),
		ExpectedReturn: i.ExpectedReturn, PaysInterest: i.PaysInterest,
	}
	err := row.Insert(ctx, s.db, boil.Infer())
	return row.ID, translate(err)
}

// UpdateInvestment changes an investment, including the goal it serves.
func (s *Store) UpdateInvestment(ctx context.Context, ledgerID int64, i domain.Investment) error {
	changed, err := models.Investments(
		models.InvestmentWhere.LedgerID.EQ(ledgerID), models.InvestmentWhere.ID.EQ(i.ID),
	).UpdateAll(ctx, s.db, models.M{
		models.InvestmentColumns.GoalID:          i.GoalID,
		models.InvestmentColumns.Name:            i.Name,
		models.InvestmentColumns.Platform:        i.Platform,
		models.InvestmentColumns.OpeningInvested: int64(i.OpeningInvested),
		models.InvestmentColumns.OpeningValue:    int64(i.OpeningValue),
		models.InvestmentColumns.ExpectedReturn:  i.ExpectedReturn,
		models.InvestmentColumns.PaysInterest:    i.PaysInterest,
		models.InvestmentColumns.Archived:        i.Archived,
	})
	return requireChange(changed, err)
}

// Investments lists investments.
func (s *Store) Investments(ctx context.Context, ledgerID int64) ([]domain.Investment, error) {
	rows, err := models.Investments(
		models.InvestmentWhere.LedgerID.EQ(ledgerID), qm.OrderBy("archived, name"),
	).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	investments := make([]domain.Investment, len(rows))
	for i, r := range rows {
		investments[i] = domain.Investment{
			ID: r.ID, GoalID: r.GoalID, Name: r.Name, Platform: r.Platform, OpenedOn: r.OpenedOn,
			OpeningInvested: domain.Rupees(r.OpeningInvested), OpeningValue: domain.Rupees(r.OpeningValue), Archived: r.Archived,
			ExpectedReturn: r.ExpectedReturn, PaysInterest: r.PaysInterest,
		}
	}
	return investments, nil
}

// SetValuation records what an investment was worth on a day, replacing that day's value.
func (s *Store) SetValuation(ctx context.Context, ledgerID int64, v domain.Valuation) error {
	row := models.InvestmentValue{LedgerID: ledgerID, InvestmentID: v.InvestmentID, ValuedOn: v.On, Value: int64(v.Value)}
	c := models.InvestmentValueColumns
	key := []string{c.LedgerID, c.InvestmentID, c.ValuedOn}
	return translate(row.Upsert(ctx, s.db, true, key, boil.Whitelist(c.Value), boil.Infer()))
}

// Valuations lists all valuations, oldest first.
func (s *Store) Valuations(ctx context.Context, ledgerID int64) ([]domain.Valuation, error) {
	rows, err := models.InvestmentValues(
		models.InvestmentValueWhere.LedgerID.EQ(ledgerID), qm.OrderBy("valued_on"),
	).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	values := make([]domain.Valuation, len(rows))
	for i, r := range rows {
		values[i] = domain.Valuation{InvestmentID: r.InvestmentID, On: r.ValuedOn, Value: domain.Rupees(r.Value)}
	}
	return values, nil
}

// AddContribution stores a contribution. Repeating a client key changes nothing.
func (s *Store) AddContribution(ctx context.Context, ledgerID int64, c domain.Contribution) error {
	row := models.Contribution{
		LedgerID: ledgerID, InvestmentID: c.InvestmentID, PersonID: null.NewInt64(c.PersonID, c.PersonID != 0),
		Amount: int64(c.Amount), ContributedOn: c.On, Note: c.Note, Opening: c.Opening, Interest: c.Interest, ClientKey: c.ClientKey,
	}
	err := translate(row.Insert(ctx, s.db, boil.Infer()))
	if errors.Is(err, domain.ErrDuplicate) {
		return nil
	}
	return err
}

// DeleteContribution removes a contribution.
func (s *Store) DeleteContribution(ctx context.Context, ledgerID, id int64) error {
	changed, err := models.Contributions(
		models.ContributionWhere.LedgerID.EQ(ledgerID), models.ContributionWhere.ID.EQ(id),
	).DeleteAll(ctx, s.db)
	return requireChange(changed, err)
}

// Contributions lists all contributions, newest first.
func (s *Store) Contributions(ctx context.Context, ledgerID int64) ([]domain.Contribution, error) {
	rows, err := models.Contributions(
		models.ContributionWhere.LedgerID.EQ(ledgerID), qm.OrderBy("contributed_on DESC, id DESC"),
	).All(ctx, s.db)
	if err != nil {
		return nil, err
	}
	contributions := make([]domain.Contribution, len(rows))
	for i, r := range rows {
		contributions[i] = domain.Contribution{
			ID: r.ID, InvestmentID: r.InvestmentID, PersonID: r.PersonID.Int64, Amount: domain.Rupees(r.Amount),
			On: r.ContributedOn, Note: r.Note, Opening: r.Opening, Interest: r.Interest, ClientKey: r.ClientKey,
		}
	}
	return contributions, nil
}

// SavingEntries lists entries that moved money into or out of investments.
func (s *Store) SavingEntries(ctx context.Context, ledgerID int64) ([]domain.EntryRecord, error) {
	return s.entries(ctx, models.EntryWhere.LedgerID.EQ(ledgerID), models.EntryWhere.InvestmentID.IsNotNull())
}
