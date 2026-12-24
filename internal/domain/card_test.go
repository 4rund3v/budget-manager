package domain

import (
	"testing"
	"time"
)

func TestCardReminder(t *testing.T) {
	const card, bank = 1, 2
	statement, due := int16(15), int16(5)
	charge := func(date string, amount Rupees) EntryRecord {
		return EntryRecord{Entry: Entry{Kind: Expense, Amount: amount, AccountID: card}, OccurredOn: day(t, date)}
	}
	payment := func(date string, amount Rupees) EntryRecord {
		return EntryRecord{Entry: Entry{Kind: Transfer, Amount: amount, AccountID: bank, ToAccountID: card}, OccurredOn: day(t, date)}
	}
	tests := map[string]struct {
		statement *int16
		today     string
		entries   []EntryRecord
		want      string
	}{
		"too early":                       {&statement, "2027-01-28", []EntryRecord{charge("2027-01-10", 900)}, ""},
		"a week before":                   {&statement, "2027-01-29", []EntryRecord{charge("2027-01-10", 900)}, "2027-02-05 900 due"},
		"on the day":                      {&statement, "2027-02-05", []EntryRecord{charge("2027-01-10", 900)}, "2027-02-05 900 due"},
		"new purchases are not due yet":   {&statement, "2027-02-01", []EntryRecord{charge("2027-01-10", 900), charge("2027-01-16", 70)}, "2027-02-05 900 due"},
		"only new purchases":              {&statement, "2027-02-01", []EntryRecord{charge("2027-01-16", 70)}, ""},
		"part paid":                       {&statement, "2027-02-01", []EntryRecord{charge("2027-01-10", 900), payment("2027-01-20", 300)}, "2027-02-05 600 due"},
		"paid":                            {&statement, "2027-02-01", []EntryRecord{charge("2027-01-10", 900), charge("2027-01-16", 70), payment("2027-01-20", 900)}, ""},
		"overdue":                         {&statement, "2027-02-07", []EntryRecord{charge("2027-01-10", 900)}, "2027-02-05 900 overdue"},
		"paid late, with new purchases":   {&statement, "2027-02-09", []EntryRecord{charge("2027-01-10", 900), charge("2027-02-02", 40), payment("2027-02-07", 900)}, ""},
		"no statement day":                {nil, "2027-02-01", []EntryRecord{charge("2027-01-16", 70)}, "2027-02-05 70 due"},
		"no statement day, never overdue": {nil, "2027-02-07", []EntryRecord{charge("2027-01-10", 900)}, ""},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			a := Account{ID: card, DueDay: &due, StatementDay: tt.statement, OpenedOn: day(t, "2026-12-20")}
			for _, e := range tt.entries {
				a.Balance += e.BalanceEffect(card)
			}
			got := ""
			if r, ok := a.Reminder(day(t, tt.today), tt.entries); ok {
				state := " due"
				if r.Overdue {
					state = " overdue"
				}
				got = r.DueOn.Format(time.DateOnly) + " " + formatRupees(r.Amount) + state
			}
			if got != tt.want {
				t.Errorf("got %q; want %q", got, tt.want)
			}
		})
	}
}

func formatRupees(r Rupees) string {
	text := ""
	for ; r > 0; r /= 10 {
		text = string(rune('0'+r%10)) + text
	}
	return text
}

// A balance entered today must not be reported as a bill missed last month.
func TestNewCardIsNotOverdue(t *testing.T) {
	statement, due := int16(15), int16(5)
	a := Account{ID: 1, Balance: -5000, DueDay: &due, StatementDay: &statement, OpenedOn: day(t, "2027-01-10")}
	if r, ok := a.Reminder(day(t, "2027-01-12"), nil); ok {
		t.Errorf("got %+v", r)
	}
}

func TestBillDates(t *testing.T) {
	statement, due := int16(10), int16(31)
	a := Account{DueDay: &due, StatementDay: &statement}
	last, next := a.Bills(day(t, "2027-02-28"))
	got := []time.Time{last.StatementOn, last.DueOn, next.StatementOn, next.DueOn}
	for i, want := range []string{"2027-01-10", "2027-01-31", "2027-02-10", "2027-02-28"} {
		if !got[i].Equal(day(t, want)) {
			t.Errorf("date %d = %s; want %s", i, got[i], want)
		}
	}
}
