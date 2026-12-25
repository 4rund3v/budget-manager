package service

import (
	"context"

	"budget-manager/internal/domain"
)

// ChangeAccount changes an account's name, card days and archived state. Its type and
// opening balance stay the same.
func (l *Ledger) ChangeAccount(ctx context.Context, s Session, changed domain.Account) error {
	accounts, err := l.store.Accounts(ctx, s.LedgerID)
	if err != nil {
		return err
	}
	for _, a := range accounts {
		if a.ID != changed.ID {
			continue
		}
		a.Name, a.StatementDay, a.DueDay, a.Archived = changed.Name, changed.StatementDay, changed.DueDay, changed.Archived
		if err := a.Validate(); err != nil {
			return err
		}
		return l.store.UpdateAccount(ctx, s.LedgerID, a)
	}
	return domain.ErrNotFound
}

// AddPerson validates and stores a person.
func (l *Ledger) AddPerson(ctx context.Context, s Session, p domain.Person) (int64, error) {
	if err := p.Validate(); err != nil {
		return 0, err
	}
	return l.store.CreatePerson(ctx, s.LedgerID, p)
}

// ChangePerson validates and updates a person.
func (l *Ledger) ChangePerson(ctx context.Context, s Session, p domain.Person) error {
	if err := p.Validate(); err != nil {
		return err
	}
	return l.store.UpdatePerson(ctx, s.LedgerID, p)
}

// People lists people with what they owe.
func (l *Ledger) People(ctx context.Context, s Session) ([]domain.Person, error) {
	return l.store.People(ctx, s.LedgerID)
}

// AddEvent validates and stores an event.
func (l *Ledger) AddEvent(ctx context.Context, s Session, e domain.Event) (int64, error) {
	if err := e.Validate(); err != nil {
		return 0, err
	}
	return l.store.CreateEvent(ctx, s.LedgerID, e)
}

// ChangeEvent validates and updates an event.
func (l *Ledger) ChangeEvent(ctx context.Context, s Session, e domain.Event) error {
	if err := e.Validate(); err != nil {
		return err
	}
	return l.store.UpdateEvent(ctx, s.LedgerID, e)
}

// Events lists events with their totals.
func (l *Ledger) Events(ctx context.Context, s Session) ([]domain.Event, error) {
	return l.store.Events(ctx, s.LedgerID)
}

// EventSpending returns an event's spending by category.
func (l *Ledger) EventSpending(ctx context.Context, s Session, eventID int64) ([]domain.CategoryTotal, error) {
	totals, err := l.store.EventSpending(ctx, s.LedgerID, eventID)
	if err != nil {
		return nil, err
	}
	return l.group(ctx, s, totals)
}

// Reminders lists card bills that are due soon or overdue.
func (l *Ledger) Reminders(ctx context.Context, s Session) ([]domain.CardReminder, error) {
	accounts, err := l.store.Accounts(ctx, s.LedgerID)
	if err != nil {
		return nil, err
	}
	today := l.today()
	var reminders []domain.CardReminder
	for _, a := range accounts {
		// Nothing owed means nothing to remind about, and saves a query.
		if a.DueDay == nil || a.Archived || a.Balance >= 0 {
			continue
		}
		var entries []domain.EntryRecord
		if last, _ := a.Bills(today); !last.StatementOn.IsZero() {
			if entries, err = l.store.AccountEntriesSince(ctx, s.LedgerID, a.ID, last.StatementOn); err != nil {
				return nil, err
			}
		}
		if reminder, ok := a.Reminder(today, entries); ok {
			reminders = append(reminders, reminder)
		}
	}
	return reminders, nil
}
