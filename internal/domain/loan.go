package domain

import (
	"cmp"
	"math"
	"slices"
	"time"
	"unicode/utf8"
)

// Loan errors.
var (
	ErrInvalidLoan     = ValidationError("loan needs a name of up to 60 characters, a rate from 0 to 100% and a first payment date")
	ErrLoanPayment     = ValidationError("enter the payment amount, or the number of payments from 1 to 600")
	ErrPaymentTooSmall = ValidationError("the payment does not cover the interest, so the loan would never end")
	ErrUnexpectedLoan  = ValidationError("only an expense can repay a loan")
)

const (
	daysPerYear = 365
	// rateScale turns a rate in hundredths of a percent into a fraction.
	rateScale       = 10_000
	maxInstallments = 600
	// earlyPaymentDays is how long before a due date a payment counts for it.
	earlyPaymentDays = 10
)

// Loan is money borrowed at interest and repaid on a schedule.
type Loan struct {
	ID     int64
	Name   string
	Lender string
	// Rate is yearly, in hundredths of a percent.
	Rate           int
	Payment        Rupees
	EveryMonths    int
	FirstPaymentOn time.Time
	Disbursements  []DatedAmount
}

// DatedAmount is money that moved on a day.
type DatedAmount struct {
	On     time.Time
	Amount Rupees
}

// LoanStatus is where a loan stands on a day.
type LoanStatus struct {
	Borrowed     Rupees
	Paid         Rupees
	InterestPaid Rupees
	// Principal and Interest are still owed.
	Principal Rupees
	Interest  Rupees
}

// Owed is what it would take to close the loan.
func (s LoanStatus) Owed() Rupees { return s.Principal + s.Interest }

// Installment is one projected payment.
type Installment struct {
	On       time.Time
	Payment  Rupees
	Interest Rupees
	// Owed is what remains after the payment.
	Owed Rupees
}

// Validate checks a loan's details.
func (l Loan) Validate() error {
	if !validName(l.Name) || utf8.RuneCountInString(l.Lender) > 60 || l.Rate < 0 || l.Rate > rateScale || l.FirstPaymentOn.IsZero() {
		return ErrInvalidLoan
	}
	if l.EveryMonths < 1 || l.EveryMonths > 12 {
		return ErrInvalidInterval
	}
	if l.Payment <= 0 || l.Payment > MaxAmount {
		return ErrLoanPayment
	}
	return nil
}

// PaymentFor returns the equal payment that repays principal in count installments.
func PaymentFor(principal Rupees, rate, everyMonths, count int) (Rupees, error) {
	if count < 1 || count > maxInstallments {
		return 0, ErrLoanPayment
	}
	if rate == 0 {
		return Rupees(math.Ceil(float64(principal) / float64(count))), nil
	}
	r := float64(rate) / rateScale * float64(everyMonths) / 12
	return Rupees(math.Ceil(float64(principal) * r / (1 - math.Pow(1+r, -float64(count))))), nil
}

// interest is simple interest for a number of days, rounded up to a rupee.
func (l Loan) interest(principal Rupees, days int) Rupees {
	const scale = rateScale * daysPerYear
	if principal <= 0 || days <= 0 {
		return 0
	}
	// The largest principal, rate and a century of days stay far below overflow.
	return (principal*Rupees(l.Rate)*Rupees(days) + scale - 1) / scale
}

// Status works through what was borrowed and paid up to today. Interest builds up daily on
// the principal, and each payment covers interest before principal.
func (l Loan) Status(payments []DatedAmount, today time.Time) LoanStatus {
	type movement struct {
		DatedAmount
		payment bool
	}
	var movements []movement
	for _, d := range l.Disbursements {
		movements = append(movements, movement{d, false})
	}
	for _, p := range payments {
		movements = append(movements, movement{p, true})
	}
	// The sort is stable, so on one day money is borrowed before it is repaid.
	slices.SortStableFunc(movements, func(a, b movement) int { return cmp.Compare(a.On.Unix(), b.On.Unix()) })

	var s LoanStatus
	since := today
	for _, m := range movements {
		if m.On.After(today) {
			break
		}
		s.Interest += l.interest(s.Principal, daysBetween(since, m.On))
		since = m.On
		if !m.payment {
			s.Borrowed += m.Amount
			s.Principal += m.Amount
			continue
		}
		toInterest := min(m.Amount, s.Interest)
		s.Paid += m.Amount
		s.InterestPaid += toInterest
		s.Interest -= toInterest
		s.Principal -= min(m.Amount-toInterest, s.Principal)
	}
	s.Interest += l.interest(s.Principal, daysBetween(since, today))
	return s
}

// Projection lists the payments left if the schedule is kept from today.
func (l Loan) Projection(status LoanStatus, payments []DatedAmount, today time.Time) ([]Installment, error) {
	var lastPayment time.Time
	for _, p := range payments {
		if p.On.After(lastPayment) && !p.On.After(today) {
			lastPayment = p.On
		}
	}
	principal, interest, since := status.Principal, status.Interest, today
	var plan []Installment
	year, month, day := l.FirstPaymentOn.Date()
	for i := 0; principal+interest > 0; i++ {
		due := dayOfMonth(year, month+time.Month(i*l.EveryMonths), day)
		if due.Before(today) || !lastPayment.Before(due.AddDate(0, 0, -earlyPaymentDays)) {
			continue
		}
		charged := l.interest(principal, daysBetween(since, due))
		interest += charged
		if len(plan) == maxInstallments {
			return nil, ErrPaymentTooSmall
		}
		payment := min(l.Payment, principal+interest)
		toInterest := min(payment, interest)
		interest -= toInterest
		principal -= payment - toInterest
		plan = append(plan, Installment{On: due, Payment: payment, Interest: toInterest, Owed: principal + interest})
		since = due
	}
	return plan, nil
}

func daysBetween(from, to time.Time) int { return int(to.Sub(from).Hours() / 24) }
