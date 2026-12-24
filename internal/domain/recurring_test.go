package domain

import (
	"errors"
	"testing"
	"time"
)

func dates(t *testing.T, list []time.Time) string {
	t.Helper()
	text := ""
	for _, d := range list {
		text += d.Format("0102 ")
	}
	return text
}

func TestDueDates(t *testing.T) {
	end := day(t, "2027-02-15")
	tests := map[string]struct {
		rule  RecurringRule
		today string
		want  string
	}{
		"31st in short months": {RecurringRule{StartsOn: day(t, "2027-01-31"), EveryMonths: 1}, "2027-04-30", "0131 0228 0331 0430 "},
		"due today":            {RecurringRule{StartsOn: day(t, "2027-01-05"), EveryMonths: 1}, "2027-02-05", "0105 0205 "},
		"not yet started":      {RecurringRule{StartsOn: day(t, "2027-01-05"), EveryMonths: 1}, "2027-01-04", ""},
		"yearly":               {RecurringRule{StartsOn: day(t, "2025-06-10"), EveryMonths: 12}, "2027-06-09", "0610 0610 "},
		"ended":                {RecurringRule{StartsOn: day(t, "2027-01-10"), EndsOn: &end, EveryMonths: 1}, "2027-12-31", "0110 0210 "},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := dates(t, tt.rule.DueDates(day(t, tt.today))); got != tt.want {
				t.Errorf("got %q; want %q", got, tt.want)
			}
		})
	}
}

func TestRaiseLeavesThePastAlone(t *testing.T) {
	rule := RecurringRule{Amounts: []AmountFrom{{day(t, "2027-01-29"), 80000}, {day(t, "2027-04-01"), 90000}}}
	for date, want := range map[string]Rupees{"2027-01-29": 80000, "2027-03-31": 80000, "2027-04-01": 90000, "2027-01-01": 0} {
		if got := rule.AmountOn(day(t, date)); got != want {
			t.Errorf("AmountOn(%s) = %d; want %d", date, got, want)
		}
	}
}

func TestRecurringRuleValidation(t *testing.T) {
	valid := RecurringRule{
		Name: "Rent", Kind: Expense, AccountID: 1, CategoryID: 1, EveryMonths: 1,
		StartsOn: day(t, "2027-01-01"), Amounts: []AmountFrom{{day(t, "2027-01-01"), 40000}},
	}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	early := day(t, "2026-01-01")
	tests := map[string]struct {
		change func(*RecurringRule)
		want   error
	}{
		"no name":      {func(r *RecurringRule) { r.Name = " " }, ErrInvalidRule},
		"no amount":    {func(r *RecurringRule) { r.Amounts = nil }, ErrInvalidRule},
		"bad interval": {func(r *RecurringRule) { r.EveryMonths = 0 }, ErrInvalidInterval},
		"early end":    {func(r *RecurringRule) { r.EndsOn = &early }, ErrInvalidEnd},
		"transfer":     {func(r *RecurringRule) { r.Kind = Transfer }, ErrUnknownKind},
		"no category":  {func(r *RecurringRule) { r.CategoryID = 0 }, ErrCategoryRequired},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			rule := valid
			tt.change(&rule)
			if err := rule.Validate(); !errors.Is(err, tt.want) {
				t.Errorf("got %v; want %v", err, tt.want)
			}
		})
	}
}
