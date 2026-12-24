package domain

import "time"

// Recurring rule errors.
var (
	ErrInvalidRule     = ValidationError("recurring item needs a name of up to 60 characters and a start date")
	ErrInvalidInterval = ValidationError("recurring item must repeat every 1 to 12 months")
	ErrInvalidEnd      = ValidationError("end date cannot be before the start date")
	ErrAmountTooEarly  = ValidationError("a new amount cannot apply before the item starts")
)

// RecurringRule describes income, an expense or a saving that repeats, such as salary, rent or a SIP.
type RecurringRule struct {
	ID           int64
	LedgerID     int64
	CreatedBy    int64
	Name         string
	Kind         EntryKind
	AccountID    int64
	CategoryID   int64
	InvestmentID int64
	LoanID       int64
	EveryMonths  int
	StartsOn     time.Time
	EndsOn       *time.Time
	// AutoPost is false when the user confirms the amount first, as for an electricity bill.
	AutoPost bool
	// Amounts is ordered by date. Each applies until the next one starts.
	Amounts []AmountFrom
}

// AmountFrom is the amount of a rule from a date onwards.
type AmountFrom struct {
	From   time.Time
	Amount Rupees
}

// Occurrence is one due date of a rule.
type Occurrence struct {
	RuleID int64
	DueOn  time.Time
}

// PendingItem is an occurrence waiting for the user to confirm its amount.
type PendingItem struct {
	Occurrence
	Name     string
	Expected Rupees
}

// Validate checks a new rule, which has exactly one amount.
func (r RecurringRule) Validate() error {
	if !validName(r.Name) || r.StartsOn.IsZero() || len(r.Amounts) != 1 {
		return ErrInvalidRule
	}
	if r.EveryMonths < 1 || r.EveryMonths > 12 {
		return ErrInvalidInterval
	}
	if r.EndsOn != nil && r.EndsOn.Before(r.StartsOn) {
		return ErrInvalidEnd
	}
	if r.Kind != Income && r.Kind != Expense && r.Kind != Saving {
		return ErrUnknownKind
	}
	return Entry{Kind: r.Kind, Amount: r.Amounts[0].Amount, AccountID: r.AccountID, CategoryID: r.CategoryID, InvestmentID: r.InvestmentID, LoanID: r.LoanID}.Validate()
}

// DueDates lists every due date up to and including today. An item due on the 31st falls
// on the last day of shorter months.
func (r RecurringRule) DueDates(today time.Time) []time.Time {
	var dates []time.Time
	year, month, day := r.StartsOn.Date()
	for i := 0; ; i++ {
		due := dayOfMonth(year, month+time.Month(i*r.EveryMonths), day)
		if due.After(today) || (r.EndsOn != nil && due.After(*r.EndsOn)) {
			return dates
		}
		dates = append(dates, due)
	}
}

// AmountOn returns the amount that applies on date.
func (r RecurringRule) AmountOn(date time.Time) Rupees {
	var amount Rupees
	for _, a := range r.Amounts {
		if a.From.After(date) {
			break
		}
		amount = a.Amount
	}
	return amount
}
