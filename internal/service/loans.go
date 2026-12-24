package service

import (
	"context"
	"errors"

	"budget-manager/internal/domain"
)

// LoanStore is the storage that Loans needs.
type LoanStore interface {
	CreateLoan(ctx context.Context, ledgerID int64, l domain.Loan) (int64, error)
	UpdateLoan(ctx context.Context, ledgerID int64, l domain.Loan) error
	SetDisbursement(ctx context.Context, ledgerID, loanID int64, d domain.DatedAmount) error
	Loans(ctx context.Context, ledgerID int64) ([]domain.Loan, error)
	LoanPayments(ctx context.Context, ledgerID int64) ([]domain.EntryRecord, error)
}

// Loans manages money borrowed at interest.
type Loans struct {
	store LoanStore
	today Clock
}

// NewLoans returns a Loans backed by store.
func NewLoans(store LoanStore, today Clock) *Loans { return &Loans{store, today} }

// LoanStanding is a loan with where it stands and the payments left. NeverEnds means the
// payment does not cover the interest.
type LoanStanding struct {
	domain.Loan
	domain.LoanStatus
	Plan      []domain.Installment
	NeverEnds bool
}

// Add stores a loan. If the payment is zero, it is worked out from the number of payments.
func (l *Loans) Add(ctx context.Context, s Session, loan domain.Loan, payments int) (int64, error) {
	if loan.Payment == 0 && loan.EveryMonths >= 1 && loan.EveryMonths <= 12 {
		var borrowed domain.Rupees
		for _, d := range loan.Disbursements {
			borrowed += d.Amount
		}
		payment, err := domain.PaymentFor(borrowed, loan.Rate, loan.EveryMonths, payments)
		if err != nil {
			return 0, err
		}
		loan.Payment = payment
	}
	if err := loan.Validate(); err != nil {
		return 0, err
	}
	return l.store.CreateLoan(ctx, s.LedgerID, loan)
}

// Change validates and updates a loan's terms.
func (l *Loans) Change(ctx context.Context, s Session, loan domain.Loan) error {
	if err := loan.Validate(); err != nil {
		return err
	}
	return l.store.UpdateLoan(ctx, s.LedgerID, loan)
}

// Disburse records another stage of a loan.
func (l *Loans) Disburse(ctx context.Context, s Session, loanID int64, d domain.DatedAmount) error {
	return l.store.SetDisbursement(ctx, s.LedgerID, loanID, d)
}

// List returns every loan with where it stands today.
func (l *Loans) List(ctx context.Context, s Session) ([]LoanStanding, error) {
	loans, err := l.store.Loans(ctx, s.LedgerID)
	if err != nil {
		return nil, err
	}
	entries, err := l.store.LoanPayments(ctx, s.LedgerID)
	if err != nil {
		return nil, err
	}
	payments := map[int64][]domain.DatedAmount{}
	for _, e := range entries {
		payments[e.LoanID] = append(payments[e.LoanID], domain.DatedAmount{On: e.OccurredOn, Amount: e.Amount})
	}
	today := l.today()
	standings := make([]LoanStanding, len(loans))
	for i, loan := range loans {
		paid := payments[loan.ID]
		status := loan.Status(paid, today)
		plan, err := loan.Projection(status, paid, today)
		if err != nil && !errors.Is(err, domain.ErrPaymentTooSmall) {
			return nil, err
		}
		standings[i] = LoanStanding{Loan: loan, LoanStatus: status, Plan: plan, NeverEnds: err != nil}
	}
	return standings, nil
}

// Worth is what the user owns less what they owe.
type Worth struct {
	Accounts    domain.Rupees // bank, wallets and cash
	Investments domain.Rupees // in the user's own goals
	People      domain.Rupees // owed to the user, less what they owe
	Cards       domain.Rupees // zero or negative
	Loans       domain.Rupees // zero or negative
	// Others is in goals that belong to other people, so it is not part of the total.
	Others domain.Rupees
}

// Total is the net worth.
func (w Worth) Total() domain.Rupees {
	return w.Accounts + w.Investments + w.People + w.Cards + w.Loans
}

// NetWorth adds up everything recorded in a ledger.
func NetWorth(ctx context.Context, s Session, ledger *Ledger, savings *Savings, loans *Loans) (Worth, error) {
	var w Worth
	accounts, err := ledger.Accounts(ctx, s)
	if err != nil {
		return w, err
	}
	for _, a := range accounts {
		if a.Type == "credit_card" {
			w.Cards += a.Balance
		} else {
			w.Accounts += a.Balance
		}
	}
	people, err := ledger.People(ctx, s)
	if err != nil {
		return w, err
	}
	for _, p := range people {
		w.People += p.Balance
	}
	goals, _, err := savings.Overview(ctx, s)
	if err != nil {
		return w, err
	}
	for _, g := range goals {
		if g.PersonID == 0 {
			w.Investments += g.Value
		} else {
			w.Others += g.Value
		}
	}
	standings, err := loans.List(ctx, s)
	if err != nil {
		return w, err
	}
	for _, l := range standings {
		w.Loans -= l.Owed()
	}
	return w, nil
}
