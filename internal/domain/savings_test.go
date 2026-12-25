package domain

import (
	"errors"
	"testing"
	"time"
)

func TestPlanPeriods(t *testing.T) {
	tests := []struct{ frequency, date, start, end string }{
		{Monthly, "2026-12-24", "2026-12-01", "2027-01-01"},
		{Yearly, "2027-03-31", "2026-04-01", "2027-04-01"},
		{Yearly, "2027-04-01", "2027-04-01", "2028-04-01"},
	}
	for _, tt := range tests {
		start, end := Goal{Frequency: tt.frequency}.Period(day(t, tt.date))
		if !start.Equal(day(t, tt.start)) || !end.Equal(day(t, tt.end)) {
			t.Errorf("%s %s = %s to %s", tt.frequency, tt.date, start, end)
		}
	}
}

// "This month 30k, next month 23k, then back to the usual amount."
func TestPlannedAmount(t *testing.T) {
	g := Goal{Targets: []Target{
		{day(t, "2027-01-01"), true, 30000},
		{day(t, "2027-02-01"), true, 23000},
		{day(t, "2026-06-01"), false, 20000},
		{day(t, "2027-05-01"), false, 25000},
	}}
	for month, want := range map[string]Rupees{
		"2026-05-01": 0, "2026-12-01": 20000, "2027-01-01": 30000, "2027-02-01": 23000, "2027-03-01": 20000, "2027-06-01": 25000,
	} {
		if got := g.Planned(day(t, month)); got != want {
			t.Errorf("Planned(%s) = %d; want %d", month, got, want)
		}
	}
}

func TestInvestmentGrowth(t *testing.T) {
	ppf := Investment{ID: 1, OpenedOn: day(t, "2026-04-01"), OpeningInvested: 600000, OpeningValue: 800000}
	flows := []Flow{
		{InvestmentID: 1, On: day(t, "2026-03-31"), Amount: 99999}, // before tracking, so already included
		{InvestmentID: 1, On: day(t, "2026-04-01"), Amount: 150000},
		{InvestmentID: 2, On: day(t, "2026-05-01"), Amount: 77777}, // another investment
		{InvestmentID: 1, On: day(t, "2027-04-02"), Amount: 150000},
	}
	if got := ppf.Position(flows, nil); got.Invested != 900000 || got.Value != 1100000 {
		t.Errorf("without a valuation = %+v", got)
	}
	values := []Valuation{{1, day(t, "2027-03-31"), 1050000}}
	got := ppf.Position(flows, values)
	if got.Invested != 900000 || got.Value != 1200000 || !got.ValuedOn.Equal(day(t, "2027-03-31")) {
		t.Errorf("with a valuation = %+v", got)
	}
	// Value rose by 250,000, of which 150,000 was added, so interest was 100,000.
	history := ppf.History(flows, values)
	if len(history) != 2 || history[1].Added != 150000 || history[1].Gain != 100000 {
		t.Errorf("history = %+v", history)
	}
}

// A valuation on the first day replaces the opening value.
func TestValuationOnFirstDay(t *testing.T) {
	i := Investment{ID: 1, OpenedOn: day(t, "2026-12-01"), OpeningInvested: 100, OpeningValue: 100}
	if got := i.Position(nil, []Valuation{{1, day(t, "2026-12-01"), 130}}); got.Value != 130 {
		t.Errorf("value = %d; want 130", got.Value)
	}
}

func TestSavingsValidation(t *testing.T) {
	start := day(t, "2026-12-01")
	valid := Investment{Name: "PPF", GoalID: 1, OpenedOn: start}
	negative := valid
	negative.OpeningValue = -1
	tests := map[string]struct{ got, want error }{
		"goal":                  {Goal{Name: "Retirement", Frequency: Yearly}.Validate(), nil},
		"goal without name":     {Goal{}.Validate(), ErrInvalidGoal},
		"unknown frequency":     {Goal{Name: "x", Frequency: "weekly"}.Validate(), ErrFrequency},
		"investment":            {valid.Validate(), nil},
		"no goal":               {Investment{Name: "PPF", OpenedOn: start}.Validate(), ErrInvalidInvestment},
		"negative value":        {negative.Validate(), ErrInvalidValue},
		"value too early":       {Valuation{On: start.Add(-24 * time.Hour)}.Validate(valid), ErrValueTooEarly},
		"saving nowhere":        {Entry{Kind: Saving, Amount: 1, AccountID: 1}.Validate(), ErrInvestmentRequired},
		"expense to investment": {Entry{Kind: Expense, Amount: 1, AccountID: 1, CategoryID: 1, InvestmentID: 1}.Validate(), ErrUnexpectedInvestment},
		"saving in a category":  {Entry{Kind: Saving, Amount: 1, AccountID: 1, CategoryID: 1, InvestmentID: 1}.Validate(), ErrUnexpectedCategory},
	}
	for name, tt := range tests {
		if !errors.Is(tt.got, tt.want) {
			t.Errorf("%s: got %v; want %v", name, tt.got, tt.want)
		}
	}
}

func TestSavingIsNotSpending(t *testing.T) {
	entries := []Entry{
		{Kind: Income, Amount: 1000, AccountID: 1, CategoryID: 1},
		{Kind: Expense, Amount: 300, AccountID: 1, CategoryID: 2},
		{Kind: Saving, Amount: 500, AccountID: 1, InvestmentID: 1},
		{Kind: Withdrawal, Amount: 100, AccountID: 1, InvestmentID: 1},
	}
	var balance Rupees
	for _, e := range entries {
		balance += e.BalanceEffect(1)
	}
	if got := Summarize(entries); got != (Totals{1000, 300, 400}) || got.Net() != 300 || balance != 300 {
		t.Errorf("totals = %+v, balance = %d", got, balance)
	}
}
