package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"budget-manager/internal/domain"

	"github.com/google/uuid"
)

// RecurringStore is the storage that Recurring needs.
type RecurringStore interface {
	CreateRecurringRule(ctx context.Context, r domain.RecurringRule) (int64, error)
	RecurringRules(ctx context.Context, ledgerID int64) ([]domain.RecurringRule, error)
	UpdateRecurringRule(ctx context.Context, r domain.RecurringRule) error
	SetRecurringAmount(ctx context.Context, ruleID int64, a domain.AmountFrom) error
	EndRecurringRule(ctx context.Context, ruleID int64, endsOn time.Time) error
	HandledDates(ctx context.Context, ruleID int64) (map[time.Time]bool, error)
	AddPending(ctx context.Context, o domain.Occurrence) error
	PostOccurrence(ctx context.Context, ledgerID, userID int64, o domain.Occurrence, e domain.EntryRecord) error
	ConfirmOccurrence(ctx context.Context, ledgerID, userID int64, o domain.Occurrence, e domain.EntryRecord) error
	SkipOccurrence(ctx context.Context, o domain.Occurrence) error
	PendingOccurrences(ctx context.Context, ledgerID int64) ([]domain.PendingItem, error)
}

// Recurring manages repeating income and expenses.
type Recurring struct {
	store  RecurringStore
	ledger *Ledger
	today  Clock
}

// NewRecurring returns a Recurring that posts entries through ledger.
func NewRecurring(store RecurringStore, ledger *Ledger, today Clock) *Recurring {
	return &Recurring{store, ledger, today}
}

// Add stores a rule and posts anything already due, starting from its start date.
func (r *Recurring) Add(ctx context.Context, s Session, rule domain.RecurringRule) (int64, error) {
	rule.LedgerID, rule.CreatedBy = s.LedgerID, s.UserID
	if err := rule.Validate(); err != nil {
		return 0, err
	}
	// Catches rules that could never post, such as a loan with no person.
	if _, err := r.entry(ctx, s, rule, rule.StartsOn, rule.Amounts[0].Amount); err != nil {
		return 0, err
	}
	id, err := r.store.CreateRecurringRule(ctx, rule)
	if err != nil {
		return 0, err
	}
	rule.ID = id
	return id, r.process(ctx, rule)
}

// Change replaces a rule's details and restarts its schedule on rule.StartsOn, which is its
// next due date. Entries already posted do not change, and dates between the old schedule
// and the new start are not filled in.
func (r *Recurring) Change(ctx context.Context, s Session, rule domain.RecurringRule) error {
	current, err := r.find(ctx, s, rule.ID)
	if err != nil {
		return err
	}
	rule.LedgerID, rule.CreatedBy = current.LedgerID, current.CreatedBy
	rule.Kind, rule.LoanID = current.Kind, current.LoanID
	if err := rule.Validate(); err != nil {
		return err
	}
	if _, err := r.entry(ctx, s, rule, rule.StartsOn, rule.Amounts[0].Amount); err != nil {
		return err
	}
	if err := r.store.UpdateRecurringRule(ctx, rule); err != nil {
		return err
	}
	return r.process(ctx, rule)
}

// List returns the rules of a ledger.
func (r *Recurring) List(ctx context.Context, s Session) ([]domain.RecurringRule, error) {
	return r.store.RecurringRules(ctx, s.LedgerID)
}

// Pending lists occurrences waiting for the user to confirm an amount.
func (r *Recurring) Pending(ctx context.Context, s Session) ([]domain.PendingItem, error) {
	return r.store.PendingOccurrences(ctx, s.LedgerID)
}

// ChangeAmount sets a rule's amount from a date onwards, as for a raise. Entries already
// posted do not change.
func (r *Recurring) ChangeAmount(ctx context.Context, s Session, ruleID int64, a domain.AmountFrom) error {
	rule, err := r.find(ctx, s, ruleID)
	if err != nil {
		return err
	}
	if a.From.Before(rule.StartsOn) {
		return domain.ErrAmountTooEarly
	}
	return r.store.SetRecurringAmount(ctx, ruleID, a)
}

// End stops a rule after a date.
func (r *Recurring) End(ctx context.Context, s Session, ruleID int64, endsOn time.Time) error {
	rule, err := r.find(ctx, s, ruleID)
	if err != nil {
		return err
	}
	if endsOn.Before(rule.StartsOn) {
		return domain.ErrInvalidEnd
	}
	return r.store.EndRecurringRule(ctx, ruleID, endsOn)
}

// Confirm posts a pending occurrence with its real amount.
func (r *Recurring) Confirm(ctx context.Context, s Session, o domain.Occurrence, amount domain.Rupees) error {
	rule, err := r.find(ctx, s, o.RuleID)
	if err != nil {
		return err
	}
	entry, err := r.entry(ctx, s, rule, o.DueOn, amount)
	if err != nil {
		return err
	}
	return r.store.ConfirmOccurrence(ctx, s.LedgerID, s.UserID, o, entry)
}

// Skip dismisses a pending occurrence.
func (r *Recurring) Skip(ctx context.Context, s Session, o domain.Occurrence) error {
	if _, err := r.find(ctx, s, o.RuleID); err != nil {
		return err
	}
	return r.store.SkipOccurrence(ctx, o)
}

// ProcessDue handles everything due in all ledgers. It is safe to run at any time, and
// one failing rule does not hold up the others.
func (r *Recurring) ProcessDue(ctx context.Context) error {
	rules, err := r.store.RecurringRules(ctx, 0)
	if err != nil {
		return err
	}
	var failures error
	for _, rule := range rules {
		if err := r.process(ctx, rule); err != nil {
			failures = errors.Join(failures, fmt.Errorf("recurring rule %d: %w", rule.ID, err))
		}
	}
	return failures
}

func (r *Recurring) process(ctx context.Context, rule domain.RecurringRule) error {
	handled, err := r.store.HandledDates(ctx, rule.ID)
	if err != nil {
		return err
	}
	for _, due := range rule.DueDates(r.today()) {
		if handled[due] {
			continue
		}
		// ErrDuplicate means another run handled this date first.
		if err := r.handle(ctx, rule, due); err != nil && !errors.Is(err, domain.ErrDuplicate) {
			return err
		}
	}
	return nil
}

func (r *Recurring) handle(ctx context.Context, rule domain.RecurringRule, due time.Time) error {
	occurrence := domain.Occurrence{RuleID: rule.ID, DueOn: due}
	if !rule.AutoPost {
		return r.store.AddPending(ctx, occurrence)
	}
	owner := Session{UserID: rule.CreatedBy, LedgerID: rule.LedgerID}
	entry, err := r.entry(ctx, owner, rule, due, rule.AmountOn(due))
	if err != nil {
		return err
	}
	return r.store.PostOccurrence(ctx, rule.LedgerID, rule.CreatedBy, occurrence, entry)
}

func (r *Recurring) entry(ctx context.Context, s Session, rule domain.RecurringRule, due time.Time, amount domain.Rupees) (domain.EntryRecord, error) {
	return r.ledger.prepare(ctx, s, domain.EntryRecord{
		Entry:         domain.Entry{Kind: rule.Kind, Amount: amount, AccountID: rule.AccountID, CategoryID: rule.CategoryID, InvestmentID: rule.InvestmentID, LoanID: rule.LoanID},
		PaymentMethod: "other", OccurredOn: due, Note: rule.Name, ClientKey: uuid.NewString(),
	})
}

func (r *Recurring) find(ctx context.Context, s Session, ruleID int64) (domain.RecurringRule, error) {
	rules, err := r.store.RecurringRules(ctx, s.LedgerID)
	if err != nil {
		return domain.RecurringRule{}, err
	}
	for _, rule := range rules {
		if rule.ID == ruleID {
			return rule, nil
		}
	}
	return domain.RecurringRule{}, domain.ErrNotFound
}
