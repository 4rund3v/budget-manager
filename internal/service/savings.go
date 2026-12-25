package service

import (
	"context"
	"slices"
	"time"
	"unicode/utf8"

	"budget-manager/internal/domain"

	"github.com/google/uuid"
)

// SavingsStore is the storage that Savings needs.
type SavingsStore interface {
	CreateGoal(ctx context.Context, ledgerID int64, g domain.Goal) (int64, error)
	UpdateGoal(ctx context.Context, ledgerID int64, g domain.Goal) error
	Goals(ctx context.Context, ledgerID int64) ([]domain.Goal, error)
	SetTarget(ctx context.Context, ledgerID, goalID int64, t domain.Target) error
	CreateInvestment(ctx context.Context, ledgerID int64, i domain.Investment) (int64, error)
	UpdateInvestment(ctx context.Context, ledgerID int64, i domain.Investment) error
	Investments(ctx context.Context, ledgerID int64) ([]domain.Investment, error)
	SetValuation(ctx context.Context, ledgerID int64, v domain.Valuation) error
	Valuations(ctx context.Context, ledgerID int64) ([]domain.Valuation, error)
	AddContribution(ctx context.Context, ledgerID int64, c domain.Contribution) error
	DeleteContribution(ctx context.Context, ledgerID, id int64) error
	Contributions(ctx context.Context, ledgerID int64) ([]domain.Contribution, error)
	SavingEntries(ctx context.Context, ledgerID int64) ([]domain.EntryRecord, error)
}

// Savings manages goals and the investments that serve them.
type Savings struct {
	store SavingsStore
	today Clock
}

// NewSavings returns a Savings backed by store.
func NewSavings(store SavingsStore, today Clock) *Savings { return &Savings{store, today} }

// GoalStatus is a goal with its progress. Saved and Planned are for the current period.
type GoalStatus struct {
	domain.Goal
	PeriodStart time.Time
	Planned     domain.Rupees
	Saved       domain.Rupees
	Invested    domain.Rupees
	Value       domain.Rupees
}

// InvestmentStatus is an investment with where it stands.
type InvestmentStatus struct {
	domain.Investment
	domain.Position
	Shares []Share
}

// Share is how much of the money put in came from another person.
type Share struct {
	PersonID int64
	Amount   domain.Rupees
}

// AddGoal validates and stores a goal.
func (v *Savings) AddGoal(ctx context.Context, s Session, g domain.Goal) (int64, error) {
	if err := g.Validate(); err != nil {
		return 0, err
	}
	return v.store.CreateGoal(ctx, s.LedgerID, g)
}

// ChangeGoal validates and updates a goal.
func (v *Savings) ChangeGoal(ctx context.Context, s Session, g domain.Goal) error {
	if err := g.Validate(); err != nil {
		return err
	}
	return v.store.UpdateGoal(ctx, s.LedgerID, g)
}

// SetTarget sets the planned amount for the period that contains t.StartsOn.
func (v *Savings) SetTarget(ctx context.Context, s Session, goalID int64, t domain.Target) error {
	goals, err := v.store.Goals(ctx, s.LedgerID)
	if err != nil {
		return err
	}
	for _, g := range goals {
		if g.ID == goalID {
			t.StartsOn, _ = g.Period(t.StartsOn)
			return v.store.SetTarget(ctx, s.LedgerID, goalID, t)
		}
	}
	return domain.ErrNotFound
}

// AddInvestment validates and stores an investment.
func (v *Savings) AddInvestment(ctx context.Context, s Session, i domain.Investment) (int64, error) {
	if err := i.Validate(); err != nil {
		return 0, err
	}
	return v.store.CreateInvestment(ctx, s.LedgerID, i)
}

// ChangeInvestment validates and updates an investment. Its start date stays the same.
func (v *Savings) ChangeInvestment(ctx context.Context, s Session, i domain.Investment) error {
	current, err := v.find(ctx, s, i.ID)
	if err != nil {
		return err
	}
	i.OpenedOn = current.OpenedOn
	if err := i.Validate(); err != nil {
		return err
	}
	return v.store.UpdateInvestment(ctx, s.LedgerID, i)
}

// SetValuation records what an investment was worth on a day.
func (v *Savings) SetValuation(ctx context.Context, s Session, value domain.Valuation) error {
	investment, err := v.find(ctx, s, value.InvestmentID)
	if err != nil {
		return err
	}
	if err := value.Validate(investment); err != nil {
		return err
	}
	return v.store.SetValuation(ctx, s.LedgerID, value)
}

// AddContribution records interest, or money from salary, an employer or another person. It raises the
// goal and stays out of the user's own reports.
func (v *Savings) AddContribution(ctx context.Context, s Session, c domain.Contribution) error {
	if _, err := uuid.Parse(c.ClientKey); err != nil {
		return ErrClientKey
	}
	if c.On.IsZero() {
		return ErrDateRequired
	}
	if utf8.RuneCountInString(c.Note) > maxNoteLength {
		return ErrNoteTooLong
	}
	if c.Interest {
		if err := v.checkInterest(ctx, s, c); err != nil {
			return err
		}
	}
	if c.Opening {
		if err := v.checkOpeningShare(ctx, s, c); err != nil {
			return err
		}
	}
	return v.store.AddContribution(ctx, s.LedgerID, c)
}

func (v *Savings) checkInterest(ctx context.Context, s Session, c domain.Contribution) error {
	if c.Opening || c.PersonID != 0 {
		return domain.ErrInterest
	}
	investment, err := v.find(ctx, s, c.InvestmentID)
	if err != nil {
		return err
	}
	if c.On.Before(investment.OpenedOn) || c.On.After(v.today()) {
		return domain.ErrInterestDate
	}
	return nil
}

func (v *Savings) checkOpeningShare(ctx context.Context, s Session, c domain.Contribution) error {
	investment, err := v.find(ctx, s, c.InvestmentID)
	if err != nil {
		return err
	}
	existing, err := v.store.Contributions(ctx, s.LedgerID)
	if err != nil {
		return err
	}
	total := c.Amount
	for _, e := range existing {
		if e.InvestmentID == c.InvestmentID && e.Opening && e.ClientKey != c.ClientKey {
			total += e.Amount
		}
	}
	if total > investment.OpeningInvested {
		return domain.ErrOpeningShare
	}
	return nil
}

// RemoveContribution deletes a contribution.
func (v *Savings) RemoveContribution(ctx context.Context, s Session, id int64) error {
	return v.store.DeleteContribution(ctx, s.LedgerID, id)
}

// Overview returns every goal and investment with its current position.
func (v *Savings) Overview(ctx context.Context, s Session) ([]GoalStatus, []InvestmentStatus, error) {
	goals, err := v.store.Goals(ctx, s.LedgerID)
	if err != nil {
		return nil, nil, err
	}
	investments, err := v.store.Investments(ctx, s.LedgerID)
	if err != nil {
		return nil, nil, err
	}
	values, err := v.store.Valuations(ctx, s.LedgerID)
	if err != nil {
		return nil, nil, err
	}
	flows, contributions, err := v.flows(ctx, s)
	if err != nil {
		return nil, nil, err
	}

	statuses := make([]InvestmentStatus, len(investments))
	for i, investment := range investments {
		statuses[i] = InvestmentStatus{investment, investment.Position(flows, values), shares(investment, contributions)}
	}
	goalStatuses := make([]GoalStatus, len(goals))
	for i, g := range goals {
		start, _ := g.Period(v.today())
		status := GoalStatus{Goal: g, PeriodStart: start, Planned: g.Planned(start)}
		for _, investment := range statuses {
			if investment.GoalID != g.ID {
				continue
			}
			status.Invested += investment.Invested
			status.Value += investment.Value
			for _, f := range flows {
				if f.InvestmentID == investment.ID && g.CountsIn(f, start) {
					status.Saved += f.Amount
				}
			}
		}
		goalStatuses[i] = status
	}
	return goalStatuses, statuses, nil
}

// shares adds up what each other person put into an investment, in order of first appearance.
func shares(i domain.Investment, contributions []domain.Contribution) []Share {
	var list []Share
	for _, c := range contributions {
		counted := c.Opening || !c.On.Before(i.OpenedOn)
		if c.InvestmentID != i.ID || c.PersonID == 0 || !counted {
			continue
		}
		at := slices.IndexFunc(list, func(s Share) bool { return s.PersonID == c.PersonID })
		if at < 0 {
			list = append(list, Share{PersonID: c.PersonID})
			at = len(list) - 1
		}
		list[at].Amount += c.Amount
	}
	return list
}

// History returns an investment's growth, oldest first, and its outside contributions.
func (v *Savings) History(ctx context.Context, s Session, id int64) ([]domain.Growth, []domain.Contribution, error) {
	investment, err := v.find(ctx, s, id)
	if err != nil {
		return nil, nil, err
	}
	values, err := v.store.Valuations(ctx, s.LedgerID)
	if err != nil {
		return nil, nil, err
	}
	flows, all, err := v.flows(ctx, s)
	if err != nil {
		return nil, nil, err
	}
	var contributions []domain.Contribution
	for _, c := range all {
		if c.InvestmentID == id {
			contributions = append(contributions, c)
		}
	}
	return investment.History(flows, values), contributions, nil
}

func (v *Savings) flows(ctx context.Context, s Session) ([]domain.Flow, []domain.Contribution, error) {
	entries, err := v.store.SavingEntries(ctx, s.LedgerID)
	if err != nil {
		return nil, nil, err
	}
	contributions, err := v.store.Contributions(ctx, s.LedgerID)
	if err != nil {
		return nil, nil, err
	}
	flows := make([]domain.Flow, 0, len(entries)+len(contributions))
	for _, e := range entries {
		// Money leaving the account enters the investment.
		flows = append(flows, domain.Flow{InvestmentID: e.InvestmentID, On: e.OccurredOn, Amount: -e.BalanceEffect(e.AccountID), Month: e.BudgetMonth})
	}
	for _, c := range contributions {
		if c.Opening {
			continue
		}
		flows = append(flows, domain.Flow{InvestmentID: c.InvestmentID, On: c.On, Amount: c.Amount, Month: domain.SalaryMonth(c.On), Interest: c.Interest})
	}
	return flows, contributions, nil
}

func (v *Savings) find(ctx context.Context, s Session, id int64) (domain.Investment, error) {
	investments, err := v.store.Investments(ctx, s.LedgerID)
	if err != nil {
		return domain.Investment{}, err
	}
	for _, i := range investments {
		if i.ID == id {
			return i, nil
		}
	}
	return domain.Investment{}, domain.ErrNotFound
}
