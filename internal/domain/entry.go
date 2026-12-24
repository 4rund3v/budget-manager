package domain

// EntryKind says how an entry affects balances and reports.
type EntryKind string

// Entry kinds.
const (
	Income     EntryKind = "income"
	Expense    EntryKind = "expense"
	Cashback   EntryKind = "cashback"
	Transfer   EntryKind = "transfer"
	Adjustment EntryKind = "adjustment"
	Saving     EntryKind = "saving"
	Withdrawal EntryKind = "withdrawal"
)

// Entry validation errors.
var (
	ErrUnknownKind          = ValidationError("unknown entry kind")
	ErrAccountRequired      = ValidationError("account is required")
	ErrCategoryRequired     = ValidationError("category is required for income and expenses")
	ErrUnexpectedCategory   = ValidationError("only income, expenses and cashback have a category")
	ErrInvestmentRequired   = ValidationError("choose the investment")
	ErrUnexpectedInvestment = ValidationError("only savings and withdrawals name an investment")
	ErrTransferTarget       = ValidationError("a transfer needs a different destination account")
	ErrUnexpectedTarget     = ValidationError("only a transfer can have a destination account")
	ErrAmountSign           = ValidationError("amount must be positive; only adjustments may be negative")
	ErrAmountRange          = ValidationError("amount is zero or too large")
)

// Entry is one recorded movement of money. Zero IDs mean "not set".
type Entry struct {
	Kind         EntryKind
	Amount       Rupees
	AccountID    int64
	ToAccountID  int64
	CategoryID   int64
	InvestmentID int64
	LoanID       int64
}

// Validate checks the rules that hold for every entry.
func (e Entry) Validate() error {
	if e.AccountID == 0 {
		return ErrAccountRequired
	}
	if e.Amount == 0 || e.Amount > MaxAmount || e.Amount < -MaxAmount {
		return ErrAmountRange
	}
	if e.Amount < 0 && e.Kind != Adjustment {
		return ErrAmountSign
	}
	if e.Kind != Transfer && e.ToAccountID != 0 {
		return ErrUnexpectedTarget
	}
	if e.LoanID != 0 && e.Kind != Expense {
		return ErrUnexpectedLoan
	}
	intoInvestment := e.Kind == Saving || e.Kind == Withdrawal
	if intoInvestment && e.InvestmentID == 0 {
		return ErrInvestmentRequired
	}
	if !intoInvestment && e.InvestmentID != 0 {
		return ErrUnexpectedInvestment
	}
	if (intoInvestment || e.Kind == Transfer || e.Kind == Adjustment) && e.CategoryID != 0 {
		return ErrUnexpectedCategory
	}
	switch e.Kind {
	case Income, Expense:
		if e.CategoryID == 0 {
			return ErrCategoryRequired
		}
	case Transfer:
		if e.ToAccountID == 0 || e.ToAccountID == e.AccountID {
			return ErrTransferTarget
		}
	case Cashback, Adjustment, Saving, Withdrawal:
	default:
		return ErrUnknownKind
	}
	return nil
}

// BalanceEffect is the change this entry makes to the given account's balance.
func (e Entry) BalanceEffect(accountID int64) Rupees {
	switch {
	case e.Kind == Transfer && accountID == e.ToAccountID:
		return e.Amount
	case accountID != e.AccountID:
		return 0
	case e.Kind == Expense || e.Kind == Transfer || e.Kind == Saving:
		return -e.Amount
	default:
		return e.Amount
	}
}

// Totals summarises entries for a report.
type Totals struct {
	Income  Rupees
	Expense Rupees
	// Saved is money put into investments less money taken out.
	Saved Rupees
}

// Net is income left after expenses and savings.
func (t Totals) Net() Rupees { return t.Income - t.Expense - t.Saved }

// Summarize applies the report rules: cashback reduces expense, and transfers and
// adjustments are ignored.
func Summarize(entries []Entry) Totals {
	var t Totals
	for _, e := range entries {
		switch e.Kind {
		case Income:
			t.Income += e.Amount
		case Expense:
			t.Expense += e.Amount
		case Cashback:
			t.Expense -= e.Amount
		case Saving:
			t.Saved += e.Amount
		case Withdrawal:
			t.Saved -= e.Amount
		case Transfer, Adjustment:
		}
	}
	return t
}
