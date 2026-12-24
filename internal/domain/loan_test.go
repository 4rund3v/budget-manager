package domain

import (
	"errors"
	"testing"
)

func TestLoanStatus(t *testing.T) {
	l := Loan{Rate: 1000, Disbursements: []DatedAmount{{day(t, "2026-01-01"), 365000}, {day(t, "2026-07-01"), 100000}}}
	// 10% on 365,000 is 100 a day.
	if got := l.Status(nil, day(t, "2026-01-31")); got.Principal != 365000 || got.Interest != 3000 || got.Owed() != 368000 {
		t.Errorf("after 30 days = %+v", got)
	}
	payments := []DatedAmount{{day(t, "2026-01-31"), 13000}, {day(t, "2026-02-10"), 500}}
	got := l.Status(payments, day(t, "2026-02-10"))
	// The first payment clears 3,000 interest and 10,000 principal. The second is all interest.
	if got.Principal != 355000 || got.InterestPaid != 3500 || got.Paid != 13500 || got.Borrowed != 365000 || got.Interest != 473 {
		t.Errorf("after payments = %+v", got)
	}
	if got := l.Status(payments, day(t, "2026-07-01")); got.Borrowed != 465000 || got.Principal != 455000 {
		t.Errorf("after second stage = %+v", got)
	}
	overpaid := l.Status([]DatedAmount{{day(t, "2026-01-01"), 400000}}, day(t, "2026-01-02"))
	if overpaid.Owed() != 0 {
		t.Errorf("overpaid = %+v", overpaid)
	}
}

func TestPaymentForRepaysOnTime(t *testing.T) {
	const principal = 1000000
	payment, err := PaymentFor(principal, 1050, 1, 60)
	if err != nil || payment != 21494 { // the usual EMI formula
		t.Fatalf("payment = %d, %v; want 21494", payment, err)
	}
	l := Loan{Rate: 1050, Payment: payment, EveryMonths: 1, FirstPaymentOn: day(t, "2026-02-01"),
		Disbursements: []DatedAmount{{day(t, "2026-01-01"), principal}}}
	today := day(t, "2026-01-01")
	plan, err := l.Projection(l.Status(nil, today), nil, today)
	if err != nil {
		t.Fatal(err)
	}
	// Daily interest differs a little from the monthly formula.
	if len(plan) < 60 || len(plan) > 61 || plan[len(plan)-1].Owed != 0 {
		t.Errorf("%d payments, last %+v", len(plan), plan[len(plan)-1])
	}
	if interestFree, err := PaymentFor(1000, 0, 1, 3); err != nil || interestFree != 334 {
		t.Errorf("interest-free = %d, %v", interestFree, err)
	}
	if _, err := PaymentFor(1000, 0, 1, 0); !errors.Is(err, ErrLoanPayment) {
		t.Errorf("no payments: %v", err)
	}
}

func TestProjectionSkipsWhatIsPaid(t *testing.T) {
	l := Loan{Rate: 0, Payment: 100, EveryMonths: 1, FirstPaymentOn: day(t, "2026-02-05"),
		Disbursements: []DatedAmount{{day(t, "2026-01-01"), 300}}}
	for name, tt := range map[string]struct {
		payments []DatedAmount
		today    string
		next     string
		count    int
	}{
		"before the first":  {nil, "2026-01-10", "2026-02-05", 3},
		"due today":         {nil, "2026-02-05", "2026-02-05", 3},
		"paid early":        {[]DatedAmount{{day(t, "2026-02-02"), 100}}, "2026-02-03", "2026-03-05", 2},
		"paid on the day":   {[]DatedAmount{{day(t, "2026-02-05"), 100}}, "2026-02-05", "2026-03-05", 2},
		"extra a while ago": {[]DatedAmount{{day(t, "2026-01-05"), 100}}, "2026-01-20", "2026-02-05", 2},
	} {
		today := day(t, tt.today)
		plan, err := l.Projection(l.Status(tt.payments, today), tt.payments, today)
		if err != nil || len(plan) != tt.count || !plan[0].On.Equal(day(t, tt.next)) {
			t.Errorf("%s: %+v, %v", name, plan, err)
		}
	}
}

func TestPaymentBelowInterestNeverEnds(t *testing.T) {
	l := Loan{Rate: 1200, Payment: 50, EveryMonths: 1, FirstPaymentOn: day(t, "2026-02-01"),
		Disbursements: []DatedAmount{{day(t, "2026-01-01"), 100000}}}
	today := day(t, "2026-01-01")
	if _, err := l.Projection(l.Status(nil, today), nil, today); !errors.Is(err, ErrPaymentTooSmall) {
		t.Errorf("error = %v", err)
	}
}

func TestLoanValidation(t *testing.T) {
	valid := Loan{Name: "College", Rate: 1050, Payment: 100, EveryMonths: 1, FirstPaymentOn: day(t, "2026-01-01")}
	if err := valid.Validate(); err != nil {
		t.Error(err)
	}
	for want, change := range map[error]func(*Loan){
		ErrInvalidLoan:     func(l *Loan) { l.Rate = -1 },
		ErrInvalidInterval: func(l *Loan) { l.EveryMonths = 13 },
		ErrLoanPayment:     func(l *Loan) { l.Payment = 0 },
	} {
		l := valid
		change(&l)
		if err := l.Validate(); !errors.Is(err, want) {
			t.Errorf("got %v; want %v", err, want)
		}
	}
	if err := (Entry{Kind: Income, Amount: 1, AccountID: 1, CategoryID: 1, LoanID: 1}).Validate(); !errors.Is(err, ErrUnexpectedLoan) {
		t.Errorf("income to a loan: %v", err)
	}
}
