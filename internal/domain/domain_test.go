package domain

import (
	"errors"
	"testing"
	"time"
)

func day(t *testing.T, text string) time.Time {
	t.Helper()
	d, err := time.Parse(time.DateOnly, text)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestParseRupees(t *testing.T) {
	valid := map[string]Rupees{
		"100": 100, "99.01": 100, "99.00": 99, "0.5": 1, "1,50,000": 150000, " 42 ": 42, "7.": 7,
		"1000000000": MaxAmount,
	}
	for text, want := range valid {
		if got, err := ParseRupees(text); err != nil || got != want {
			t.Errorf("ParseRupees(%q) = %d, %v; want %d", text, got, err, want)
		}
	}
	for _, text := range []string{"", "0", "0.00", "-5", "abc", "1.2.3", "1e5", ".5", "1000000000.01", "9223372036854775807", "99999999999999999999"} {
		if got, err := ParseRupees(text); !errors.Is(err, ErrInvalidAmount) {
			t.Errorf("ParseRupees(%q) = %d, %v; want ErrInvalidAmount", text, got, err)
		}
	}
}

func TestBudgetMonths(t *testing.T) {
	tests := []struct{ date, month, salaryMonth string }{
		{"2026-12-24", "2026-12", "2026-12"},
		{"2026-12-25", "2026-12", "2027-01"},
		{"2026-12-29", "2026-12", "2027-01"},
		{"2027-01-01", "2027-01", "2027-01"},
		{"2027-01-31", "2027-01", "2027-02"},
		{"2027-02-28", "2027-02", "2027-03"},
	}
	for _, tt := range tests {
		d := day(t, tt.date)
		if got := MonthOf(d).String(); got != tt.month {
			t.Errorf("MonthOf(%s) = %s; want %s", tt.date, got, tt.month)
		}
		if got := SalaryMonth(d).String(); got != tt.salaryMonth {
			t.Errorf("SalaryMonth(%s) = %s; want %s", tt.date, got, tt.salaryMonth)
		}
	}
}

func TestParseBudgetMonth(t *testing.T) {
	m, err := ParseBudgetMonth("2027-01")
	if err != nil || m.String() != "2027-01" {
		t.Errorf("got %v, %v", m, err)
	}
	if _, err := ParseBudgetMonth("2027-13"); err == nil {
		t.Error("month 13 was accepted")
	}
}

// Buying on a card and paying the bill later must count as one expense.
func TestCardPurchaseIsNotDoubleCounted(t *testing.T) {
	const bank, card = 1, 2
	entries := []Entry{
		{Kind: Income, Amount: 50000, AccountID: bank, CategoryID: 1},
		{Kind: Expense, Amount: 2000, AccountID: card, CategoryID: 2},
		{Kind: Cashback, Amount: 100, AccountID: card},
		{Kind: Transfer, Amount: 1900, AccountID: bank, ToAccountID: card},
	}
	var bankBalance, cardBalance Rupees
	for _, e := range entries {
		if err := e.Validate(); err != nil {
			t.Fatal(err)
		}
		bankBalance += e.BalanceEffect(bank)
		cardBalance += e.BalanceEffect(card)
	}
	if bankBalance != 48100 || cardBalance != 0 {
		t.Errorf("bank %d, card %d; want 48100, 0", bankBalance, cardBalance)
	}
	if got := Summarize(entries); got.Income != 50000 || got.Expense != 1900 || got.Net() != 48100 {
		t.Errorf("totals = %+v", got)
	}
}

func TestAdjustmentMovesBalanceOnly(t *testing.T) {
	e := Entry{Kind: Adjustment, Amount: -300, AccountID: 1}
	if err := e.Validate(); err != nil {
		t.Fatal(err)
	}
	if e.BalanceEffect(1) != -300 || Summarize([]Entry{e}) != (Totals{}) {
		t.Error("adjustment must change the balance and not the report")
	}
}

func TestEntryValidation(t *testing.T) {
	tests := map[string]struct {
		entry Entry
		want  error
	}{
		"no account":         {Entry{Kind: Expense, Amount: 1, CategoryID: 1}, ErrAccountRequired},
		"zero amount":        {Entry{Kind: Expense, AccountID: 1, CategoryID: 1}, ErrAmountRange},
		"negative expense":   {Entry{Kind: Expense, Amount: -1, AccountID: 1, CategoryID: 1}, ErrAmountSign},
		"no category":        {Entry{Kind: Expense, Amount: 1, AccountID: 1}, ErrCategoryRequired},
		"transfer nowhere":   {Entry{Kind: Transfer, Amount: 1, AccountID: 1}, ErrTransferTarget},
		"transfer to itself": {Entry{Kind: Transfer, Amount: 1, AccountID: 1, ToAccountID: 1}, ErrTransferTarget},
		"expense with target": {
			Entry{Kind: Expense, Amount: 1, AccountID: 1, ToAccountID: 2, CategoryID: 1}, ErrUnexpectedTarget,
		},
		"unknown kind": {Entry{Kind: "gift", Amount: 1, AccountID: 1}, ErrUnknownKind},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if err := tt.entry.Validate(); !errors.Is(err, tt.want) {
				t.Errorf("got %v; want %v", err, tt.want)
			}
		})
	}
}
