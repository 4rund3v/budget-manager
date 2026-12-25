package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// ValidationError is a rule broken by user input. Its text is safe to show to the user.
type ValidationError string

func (e ValidationError) Error() string { return string(e) }

// Errors shared by storage and use cases.
var (
	ErrNotFound         = errors.New("not found")
	ErrInvalidReference = ValidationError("account or category does not exist in this ledger")
	ErrDuplicate        = errors.New("name is already in use")
	ErrInvalidAccount   = ValidationError("account needs a name of up to 60 characters, a known type and a start date")
	ErrCardDueDay       = ValidationError("a credit card needs a due day from 1 to 31, and other accounts cannot have one")
	ErrCategoryNeeded   = ValidationError("the app relies on this category, so it cannot be deleted")
	ErrCategoryHasParts = ValidationError("move the categories inside this one out first")
	ErrCategoryInUse    = ValidationError("choose another category for the entries and recurring items that use this one")
	ErrCategoryTarget   = ValidationError("the entries need another category of the same kind that does not name a person")
	ErrCategoryName     = ValidationError("the app relies on this category's name, so it cannot be changed")
	ErrCategoryGroup    = ValidationError("a category can only be part of another main category of the same kind")
	ErrInvalidCategory  = ValidationError("category needs a name of up to 60 characters and a kind of income or expense")
)

// Account holds money: a bank account, credit card, wallet or cash in hand.
type Account struct {
	ID             int64
	Name           string
	Type           string
	OpeningBalance Rupees
	OpenedOn       time.Time
	StatementDay   *int16
	DueDay         *int16
	Archived       bool
	Balance        Rupees
}

// Validate checks the details of a new account.
func (a Account) Validate() error {
	switch a.Type {
	case "bank", "credit_card", "wallet", "cash":
	default:
		return ErrInvalidAccount
	}
	if !validName(a.Name) || a.OpenedOn.IsZero() || a.OpeningBalance > MaxAmount || a.OpeningBalance < -MaxAmount {
		return ErrInvalidAccount
	}
	isCard := a.Type == "credit_card"
	if isCard != (a.DueDay != nil) || (!isCard && a.StatementDay != nil) || !validDay(a.DueDay) || !validDay(a.StatementDay) {
		return ErrCardDueDay
	}
	return nil
}

func validDay(day *int16) bool { return day == nil || (*day >= 1 && *day <= 31) }

func validName(name string) bool {
	return strings.TrimSpace(name) != "" && utf8.RuneCountInString(name) <= 60
}

// Category groups income or expenses.
type Category struct {
	ID int64
	// ParentID is the category that this one is part of, or zero.
	ParentID int64
	Name     string
	Kind     EntryKind
	IsSalary bool
	// IsLoan means that each entry names a person.
	IsLoan   bool
	Archived bool
}

// Validate checks the details of a new category.
func (c Category) Validate() error {
	if !validName(c.Name) || (c.Kind != Income && c.Kind != Expense) || (c.IsSalary && c.Kind != Income) {
		return ErrInvalidCategory
	}
	return nil
}

// EntryRecord is a stored entry with its descriptive details.
type EntryRecord struct {
	Entry
	ID            int64
	PaymentMethod string
	OccurredOn    time.Time
	BudgetMonth   BudgetMonth
	Note          string
	ClientKey     string
	PersonID      int64
	EventID       int64
}

// CategoryTotal is the net spending in one category. ID 0 is uncategorised cashback.
type CategoryTotal struct {
	CategoryID int64
	Name       string
	Amount     Rupees
	// Within divides the amount, if the category has parts.
	Within []CategoryTotal
}

// MonthTotals is one point of the monthly trend.
type MonthTotals struct {
	Month BudgetMonth
	Totals
}
