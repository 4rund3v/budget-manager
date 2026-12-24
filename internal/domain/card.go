package domain

import "time"

// ReminderDays is how long before its due date a card bill is shown.
const ReminderDays = 7

// CardBill is a credit card payment. StatementOn is zero if the statement day is unknown.
type CardBill struct {
	DueOn       time.Time
	StatementOn time.Time
}

// CardReminder is a bill that needs attention.
type CardReminder struct {
	AccountID int64
	Name      string
	DueOn     time.Time
	Amount    Rupees
	Overdue   bool
}

// Bills returns the card's last bill due before today and the next one due from today.
func (a Account) Bills(today time.Time) (last, next CardBill) {
	year, month, _ := today.Date()
	due := dayOfMonth(year, month, int(*a.DueDay))
	if due.Before(today) {
		return a.bill(year, month), a.bill(year, month+1)
	}
	return a.bill(year, month-1), a.bill(year, month)
}

func (a Account) bill(year int, month time.Month) CardBill {
	bill := CardBill{DueOn: dayOfMonth(year, month, int(*a.DueDay))}
	if a.StatementDay != nil {
		bill.StatementOn = dayOfMonth(year, month, int(*a.StatementDay))
		if !bill.StatementOn.Before(bill.DueOn) {
			bill.StatementOn = dayOfMonth(year, month-1, int(*a.StatementDay))
		}
	}
	return bill
}

// Unpaid returns what is left of a bill. Purchases after the statement belong to the next
// bill, so they are left out. Payments count whenever they were made.
func (a Account) Unpaid(bill CardBill, entries []EntryRecord) Rupees {
	owed := -a.Balance
	for _, e := range entries {
		inBalance := !e.OccurredOn.Before(a.OpenedOn)
		if effect := e.BalanceEffect(a.ID); inBalance && effect < 0 && !bill.StatementOn.IsZero() && e.OccurredOn.After(bill.StatementOn) {
			owed += effect
		}
	}
	return max(0, owed)
}

// Reminder returns the card's bill if it needs attention today. The entries must include
// all those since the last bill's statement.
func (a Account) Reminder(today time.Time, entries []EntryRecord) (CardReminder, bool) {
	last, next := a.Bills(today)
	reminder := CardReminder{AccountID: a.ID, Name: a.Name}
	// Without a statement day, a new purchase would look like an unpaid old bill.
	if !last.StatementOn.IsZero() && !last.DueOn.Before(a.OpenedOn) {
		if amount := a.Unpaid(last, entries); amount > 0 {
			reminder.DueOn, reminder.Amount, reminder.Overdue = last.DueOn, amount, true
			return reminder, true
		}
	}
	if next.DueOn.After(today.AddDate(0, 0, ReminderDays)) || next.StatementOn.After(today) {
		return reminder, false
	}
	reminder.DueOn, reminder.Amount = next.DueOn, a.Unpaid(next, entries)
	return reminder, reminder.Amount > 0
}

// dayOfMonth returns a day in a month, or the last day of a month too short to have it.
func dayOfMonth(year int, month time.Month, day int) time.Time {
	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	return first.AddDate(0, 0, min(day, first.AddDate(0, 1, -1).Day())-1)
}
