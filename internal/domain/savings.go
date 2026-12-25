package domain

import (
	"time"
	"unicode/utf8"
)

// Savings errors.
var (
	ErrInvalidGoal       = ValidationError("goal needs a name of up to 60 characters, and a target of zero or more")
	ErrFrequency         = ValidationError("plan must be monthly, yearly or empty")
	ErrInvalidInvestment = ValidationError("investment needs a name of up to 60 characters, a goal and a start date")
	ErrInvalidValue      = ValidationError("value must be between 0 and 1,000,000,000")
	ErrOpeningShare      = ValidationError("the shares cannot add up to more than the first amount put in")
	ErrValueTooEarly     = ValidationError("a value cannot be older than the investment's start here")
)

// How often a goal's plan repeats.
const (
	Monthly = "monthly"
	Yearly  = "yearly"
)

// financialYearStart is April, when India's financial year and the PPF limit begin.
const financialYearStart = time.April

// Goal is something the user saves for.
type Goal struct {
	ID int64
	// PersonID is whose money the goal holds. Zero means the user's own.
	PersonID     int64
	Name         string
	TargetAmount Rupees
	TargetDate   *time.Time
	Frequency    string
	Targets      []Target
}

// Target is a planned saving from a period onwards, or for that period only if Once is set.
type Target struct {
	StartsOn time.Time
	Once     bool
	Amount   Rupees
}

// Validate checks a goal's details.
func (g Goal) Validate() error {
	if !validName(g.Name) || g.TargetAmount < 0 || g.TargetAmount > MaxAmount {
		return ErrInvalidGoal
	}
	switch g.Frequency {
	case "", Monthly, Yearly:
		return nil
	default:
		return ErrFrequency
	}
}

// Period returns the first day of the plan's period that contains date, and of the next one.
func (g Goal) Period(date time.Time) (start, end time.Time) {
	year, month, _ := date.Date()
	if g.Frequency != Yearly {
		start = time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
		return start, start.AddDate(0, 1, 0)
	}
	if month < financialYearStart {
		year--
	}
	start = time.Date(year, financialYearStart, 1, 0, 0, 0, 0, time.UTC)
	return start, start.AddDate(1, 0, 0)
}

// CountsIn reports whether a flow counts towards the period that starts on start. Yearly
// plans go by the real date, because tax limits such as PPF's do.
func (g Goal) CountsIn(f Flow, start time.Time) bool {
	if g.Frequency == Yearly {
		from, _ := g.Period(f.On)
		return from.Equal(start)
	}
	return f.Month.FirstDay().Equal(start)
}

// Planned returns the amount planned for the period starting on start. An amount for that
// period alone wins over the repeating one.
func (g Goal) Planned(start time.Time) Rupees {
	var latest Target
	for _, t := range g.Targets {
		switch {
		case t.Once && t.StartsOn.Equal(start):
			return t.Amount
		case !t.Once && !t.StartsOn.After(start) && !t.StartsOn.Before(latest.StartsOn):
			latest = t
		}
	}
	return latest.Amount
}

// Investment is a holding on one platform that serves one goal.
type Investment struct {
	ID       int64
	GoalID   int64
	Name     string
	Platform string
	// What had been put in, and what it was worth, when tracking began.
	OpenedOn        time.Time
	OpeningInvested Rupees
	OpeningValue    Rupees
	Archived        bool
}

// Validate checks an investment's details.
func (i Investment) Validate() error {
	if !validName(i.Name) || i.GoalID == 0 || i.OpenedOn.IsZero() || utf8.RuneCountInString(i.Platform) > 60 {
		return ErrInvalidInvestment
	}
	if !validValue(i.OpeningInvested) || !validValue(i.OpeningValue) {
		return ErrInvalidValue
	}
	return nil
}

func validValue(r Rupees) bool { return r >= 0 && r <= MaxAmount }

// Flow is money going into an investment, or out of it if negative.
type Flow struct {
	InvestmentID int64
	On           time.Time
	Amount       Rupees
	// Month is the budget month it counts for.
	Month BudgetMonth
}

// Valuation is what an investment was worth at the end of a day.
type Valuation struct {
	InvestmentID int64
	On           time.Time
	Value        Rupees
}

// Validate checks a valuation of i.
func (v Valuation) Validate(i Investment) error {
	if !validValue(v.Value) {
		return ErrInvalidValue
	}
	if v.On.Before(i.OpenedOn) {
		return ErrValueTooEarly
	}
	return nil
}

// Contribution is money that reached an investment without passing through an account.
// A zero PersonID means it came from salary or an employer.
type Contribution struct {
	ID           int64
	InvestmentID int64
	PersonID     int64
	Amount       Rupees
	On           time.Time
	Note         string
	// Opening means it is a share of the investment's opening amount, not new money.
	Opening   bool
	ClientKey string
}

// Position is where an investment stands.
type Position struct {
	Invested Rupees
	Value    Rupees
	ValuedOn time.Time
}

// Growth is how an investment grew up to one valuation.
type Growth struct {
	On    time.Time
	Value Rupees
	// Added is the money put in since the previous valuation, and Gain is the rest.
	Added Rupees
	Gain  Rupees
}

// Position returns what was put in and what it is worth. Money added since the last
// valuation counts at face value, so that adding money never looks like a loss.
func (i Investment) Position(flows []Flow, values []Valuation) Position {
	p := Position{Invested: i.OpeningInvested, Value: i.OpeningValue, ValuedOn: i.OpenedOn}
	valued := false
	for _, v := range values {
		if v.InvestmentID == i.ID && (!valued || v.On.After(p.ValuedOn)) {
			p.Value, p.ValuedOn, valued = v.Value, v.On, true
		}
	}
	for _, f := range flows {
		if f.InvestmentID != i.ID || f.On.Before(i.OpenedOn) {
			continue
		}
		p.Invested += f.Amount
		if !valued || f.On.After(p.ValuedOn) {
			p.Value += f.Amount
		}
	}
	return p
}

// History returns the growth between valuations, which must be ordered by date.
func (i Investment) History(flows []Flow, values []Valuation) []Growth {
	history := []Growth{{On: i.OpenedOn, Value: i.OpeningValue}}
	for _, v := range values {
		if v.InvestmentID != i.ID {
			continue
		}
		previous := history[len(history)-1]
		g := Growth{On: v.On, Value: v.Value}
		for _, f := range flows {
			// Money added on the first day came after the opening value.
			after := f.On.After(previous.On) || (len(history) == 1 && f.On.Equal(previous.On))
			if f.InvestmentID == i.ID && after && !f.On.After(v.On) {
				g.Added += f.Amount
			}
		}
		g.Gain = g.Value - previous.Value - g.Added
		history = append(history, g)
	}
	return history
}
