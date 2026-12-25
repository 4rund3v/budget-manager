// Package service holds the use cases. It applies the domain rules and talks to storage
// through interfaces, so it knows nothing about HTTP or SQL.
package service

import (
	"context"
	"time"
	"unicode/utf8"

	"budget-manager/internal/domain"

	"github.com/google/uuid"
)

// Entry detail errors.
var (
	ErrPaymentMethod = domain.ValidationError("payment method must be upi, card, cash or other")
	ErrDateRequired  = domain.ValidationError("date is required")
	ErrNoteTooLong   = domain.ValidationError("note must be at most 500 characters")
	ErrClientKey     = domain.ValidationError("client key must be a UUID")
)

const (
	maxNoteLength = 500
	trendMonths   = 12
)

// LedgerStore is the storage that Ledger needs.
type LedgerStore interface {
	CreateAccount(ctx context.Context, ledgerID int64, a domain.Account) (int64, error)
	Accounts(ctx context.Context, ledgerID int64) ([]domain.Account, error)
	CreateCategory(ctx context.Context, ledgerID int64, c domain.Category) (int64, error)
	Categories(ctx context.Context, ledgerID int64) ([]domain.Category, error)
	SetCategoryParent(ctx context.Context, ledgerID, id, parentID int64) error
	CreateEntry(ctx context.Context, ledgerID, userID int64, e domain.EntryRecord) (int64, error)
	UpdateEntry(ctx context.Context, ledgerID, userID int64, e domain.EntryRecord) error
	DeleteEntry(ctx context.Context, ledgerID, userID, entryID int64) error
	Entries(ctx context.Context, ledgerID int64, f domain.EntryFilter) ([]domain.EntryRecord, error)
	AccountEntriesSince(ctx context.Context, ledgerID, accountID int64, after time.Time) ([]domain.EntryRecord, error)
	UpdateAccount(ctx context.Context, ledgerID int64, a domain.Account) error
	CreatePerson(ctx context.Context, ledgerID int64, p domain.Person) (int64, error)
	UpdatePerson(ctx context.Context, ledgerID int64, p domain.Person) error
	People(ctx context.Context, ledgerID int64) ([]domain.Person, error)
	CreateEvent(ctx context.Context, ledgerID int64, e domain.Event) (int64, error)
	UpdateEvent(ctx context.Context, ledgerID int64, e domain.Event) error
	Events(ctx context.Context, ledgerID int64) ([]domain.Event, error)
	EventSpending(ctx context.Context, ledgerID, eventID int64) ([]domain.CategoryTotal, error)
	SpendingByCategory(ctx context.Context, ledgerID int64, month domain.BudgetMonth) ([]domain.CategoryTotal, error)
	Trend(ctx context.Context, ledgerID int64, first, last domain.BudgetMonth) ([]domain.MonthTotals, error)
	RecurringSpending(ctx context.Context, ledgerID int64, first, last domain.BudgetMonth) (map[domain.BudgetMonth]domain.Rupees, error)
}

// Session identifies who is acting and on which ledger.
type Session struct{ UserID, LedgerID int64 }

// Ledger records money and reports on it.
type Ledger struct {
	store LedgerStore
	today Clock
}

// NewLedger returns a Ledger backed by store.
func NewLedger(store LedgerStore, today Clock) *Ledger { return &Ledger{store, today} }

// AddAccount validates and stores an account.
func (l *Ledger) AddAccount(ctx context.Context, s Session, a domain.Account) (int64, error) {
	if err := a.Validate(); err != nil {
		return 0, err
	}
	return l.store.CreateAccount(ctx, s.LedgerID, a)
}

// Accounts lists accounts with balances.
func (l *Ledger) Accounts(ctx context.Context, s Session) ([]domain.Account, error) {
	return l.store.Accounts(ctx, s.LedgerID)
}

// AddCategory validates and stores a category.
func (l *Ledger) AddCategory(ctx context.Context, s Session, c domain.Category) (int64, error) {
	if err := c.Validate(); err != nil {
		return 0, err
	}
	if err := l.checkParent(ctx, s, c, c.ParentID); err != nil {
		return 0, err
	}
	return l.store.CreateCategory(ctx, s.LedgerID, c)
}

// MoveCategory makes a category part of another one, or a main category if parentID is zero.
func (l *Ledger) MoveCategory(ctx context.Context, s Session, id, parentID int64) error {
	categories, err := l.store.Categories(ctx, s.LedgerID)
	if err != nil {
		return err
	}
	for _, c := range categories {
		if c.ID == id {
			if err := l.checkParent(ctx, s, c, parentID); err != nil {
				return err
			}
			return l.store.SetCategoryParent(ctx, s.LedgerID, id, parentID)
		}
	}
	return domain.ErrNotFound
}

func (l *Ledger) checkParent(ctx context.Context, s Session, c domain.Category, parentID int64) error {
	if parentID == 0 {
		return nil
	}
	categories, err := l.store.Categories(ctx, s.LedgerID)
	if err != nil {
		return err
	}
	for _, parent := range categories {
		if parent.ID == parentID {
			return c.CanJoin(parent, categories)
		}
	}
	return domain.ErrInvalidReference
}

// spending returns a month's spending, with categories inside the ones they are part of.
func (l *Ledger) spending(ctx context.Context, s Session, month domain.BudgetMonth) ([]domain.CategoryTotal, error) {
	totals, err := l.store.SpendingByCategory(ctx, s.LedgerID, month)
	if err != nil {
		return nil, err
	}
	return l.group(ctx, s, totals)
}

func (l *Ledger) group(ctx context.Context, s Session, totals []domain.CategoryTotal) ([]domain.CategoryTotal, error) {
	categories, err := l.store.Categories(ctx, s.LedgerID)
	if err != nil {
		return nil, err
	}
	return domain.GroupSpending(totals, categories), nil
}

// Categories lists categories.
func (l *Ledger) Categories(ctx context.Context, s Session) ([]domain.Category, error) {
	return l.store.Categories(ctx, s.LedgerID)
}

// AddEntry validates and stores an entry. A zero budget month is filled in from the date.
func (l *Ledger) AddEntry(ctx context.Context, s Session, e domain.EntryRecord) (int64, error) {
	if _, err := uuid.Parse(e.ClientKey); err != nil {
		return 0, ErrClientKey
	}
	e, err := l.prepare(ctx, s, e)
	if err != nil {
		return 0, err
	}
	return l.store.CreateEntry(ctx, s.LedgerID, s.UserID, e)
}

// ChangeEntry validates and replaces an entry.
func (l *Ledger) ChangeEntry(ctx context.Context, s Session, e domain.EntryRecord) error {
	e, err := l.prepare(ctx, s, e)
	if err != nil {
		return err
	}
	return l.store.UpdateEntry(ctx, s.LedgerID, s.UserID, e)
}

// RemoveEntry deletes an entry.
func (l *Ledger) RemoveEntry(ctx context.Context, s Session, entryID int64) error {
	return l.store.DeleteEntry(ctx, s.LedgerID, s.UserID, entryID)
}

// Entries lists the entries that match a filter, newest first.
func (l *Ledger) Entries(ctx context.Context, s Session, f domain.EntryFilter) ([]domain.EntryRecord, error) {
	return l.store.Entries(ctx, s.LedgerID, f)
}

// Report is the summary of one month and the months leading up to it.
type Report struct {
	Month      domain.BudgetMonth
	Totals     domain.Totals
	Categories []domain.CategoryTotal
	Trend      []domain.MonthTotals
}

// Report summarises a month.
func (l *Ledger) Report(ctx context.Context, s Session, month domain.BudgetMonth) (Report, error) {
	categories, err := l.spending(ctx, s, month)
	if err != nil {
		return Report{}, err
	}
	first := domain.MonthOf(month.FirstDay().AddDate(0, 1-trendMonths, 0))
	trend, err := l.store.Trend(ctx, s.LedgerID, first, month)
	if err != nil {
		return Report{}, err
	}
	report := Report{Month: month, Categories: categories, Trend: trend}
	if len(trend) > 0 {
		report.Totals = trend[len(trend)-1].Totals
	}
	return report, nil
}

func (l *Ledger) prepare(ctx context.Context, s Session, e domain.EntryRecord) (domain.EntryRecord, error) {
	if err := e.Validate(); err != nil {
		return e, err
	}
	switch e.PaymentMethod {
	case "upi", "card", "cash", "other":
	default:
		return e, ErrPaymentMethod
	}
	if e.OccurredOn.IsZero() {
		return e, ErrDateRequired
	}
	if utf8.RuneCountInString(e.Note) > maxNoteLength {
		return e, ErrNoteTooLong
	}
	category, err := l.category(ctx, s, e)
	if err != nil {
		return e, err
	}
	if category.IsLoan && e.PersonID == 0 {
		return e, domain.ErrPersonRequired
	}
	if !category.IsLoan && e.PersonID != 0 {
		return e, domain.ErrUnexpectedPerson
	}
	if e.BudgetMonth == (domain.BudgetMonth{}) {
		e.BudgetMonth = domain.MonthOf(e.OccurredOn)
		if category.IsSalary || e.Kind == domain.Saving {
			e.BudgetMonth = domain.SalaryMonth(e.OccurredOn)
		}
	}
	return e, nil
}

// category returns the category of income or an expense, and an empty one for other kinds.
func (l *Ledger) category(ctx context.Context, s Session, e domain.EntryRecord) (domain.Category, error) {
	if e.Kind != domain.Income && e.Kind != domain.Expense {
		return domain.Category{}, nil
	}
	categories, err := l.store.Categories(ctx, s.LedgerID)
	if err != nil {
		return domain.Category{}, err
	}
	for _, c := range categories {
		if c.ID == e.CategoryID && c.Kind == e.Kind {
			return c, nil
		}
	}
	return domain.Category{}, domain.ErrInvalidReference
}
