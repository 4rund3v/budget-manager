package domain

import "time"

// Errors for people and events.
var (
	ErrInvalidPerson    = ValidationError("person needs a name of up to 60 characters")
	ErrPersonRequired   = ValidationError("choose who the loan is with")
	ErrUnexpectedPerson = ValidationError("only loan categories can name a person")
	ErrInvalidEvent     = ValidationError("event needs a name of up to 60 characters and a start date")
)

// Person is someone the user lends to or borrows from.
type Person struct {
	ID   int64
	Name string
	// OpeningBalance was owed before tracking began.
	OpeningBalance Rupees
	// Balance is positive when they owe the user, and negative when the user owes them.
	Balance Rupees
}

// Validate checks a person's details.
func (p Person) Validate() error {
	if !validName(p.Name) {
		return ErrInvalidPerson
	}
	if p.OpeningBalance > MaxAmount || p.OpeningBalance < -MaxAmount {
		return ErrAmountRange
	}
	return nil
}

// Event groups entries across categories and months, such as a trip.
type Event struct {
	ID       int64
	Name     string
	StartsOn time.Time
	EndsOn   *time.Time
	Totals   Totals
}

// Validate checks an event's details.
func (e Event) Validate() error {
	if !validName(e.Name) || e.StartsOn.IsZero() {
		return ErrInvalidEvent
	}
	if e.EndsOn != nil && e.EndsOn.Before(e.StartsOn) {
		return ErrInvalidEnd
	}
	return nil
}

// EntryFilter selects entries. Zero values do not filter.
type EntryFilter struct {
	From, To                      BudgetMonth
	CategoryID, PersonID, EventID int64
	InvestmentID, LoanID          int64
}
