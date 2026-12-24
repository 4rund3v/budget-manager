package httpapi

import (
	"fmt"
	"testing"
)

func TestLoanAndNetWorth(t *testing.T) {
	t.Parallel()
	w := newWorld(t) // 24 December 2026
	loan := map[string]any{
		"name": "College", "lender": "SBI", "rate": 10, "everyMonths": 1, "firstPaymentOn": "2027-01-05",
		"borrowed": 365000, "borrowedOn": "2026-12-04", "payments": 12,
	}
	id := w.send("POST", "/api/loans", loan, 201)["id"]
	w.send("POST", "/api/loans", map[string]any{"name": "Bad", "rate": 10, "everyMonths": 1, "firstPaymentOn": "2027-01-05", "borrowed": 1000, "borrowedOn": "2026-12-04"}, 400)

	get := func() map[string]any { return w.items("/api/loans")[0].(map[string]any) }
	// 20 days at 100 a day.
	if got := get(); got["owed"] != 367000.0 || got["interest"] != 2000.0 || got["payment"] != 32090.0 || len(got["plan"].([]any)) < 12 {
		t.Errorf("loan = %v", got)
	}
	w.entry("expense", "12000", "Loan repayment", "2026-12-24", map[string]any{"loanId": id}, 201)
	w.entry("income", "1", "Other income", "2026-12-24", map[string]any{"loanId": id}, 400)
	if got := get(); got["owed"] != 355000.0 || got["interestPaid"] != 2000.0 || got["paid"] != 12000.0 {
		t.Errorf("after payment = %v", got)
	}
	path := fmt.Sprintf("/api/loans/%v", id)
	w.send("POST", path+"/disbursements", map[string]any{"date": "2026-12-24", "amount": "100000"}, 204)
	w.send("PUT", path, map[string]any{"name": "College", "rate": 9.5, "everyMonths": 1, "firstPaymentOn": "2027-01-05", "payment": 100}, 204)
	if got := get(); got["borrowed"] != 465000.0 || got["rate"] != 9.5 || got["neverEnds"] != true {
		t.Errorf("after changes = %v", got)
	}

	w.send("POST", "/api/people", map[string]any{"name": "Ravi", "openingBalance": 3000}, 201)
	w.entry("expense", "500", "Groceries", "2026-12-24", map[string]any{"accountId": w.card}, 201)
	goal := w.send("POST", "/api/goals", map[string]any{"name": "Freedom"}, 201)["id"]
	w.send("POST", "/api/investments", map[string]any{"name": "Fund", "goalId": goal, "openedOn": "2026-12-01", "openingInvested": 100, "openingValue": 700}, 201)
	worth := w.send("GET", "/api/worth", nil, 200)
	sum := 0.0
	for name, want := range map[string]float64{"accounts": -12000, "cards": -500, "people": 3000, "investments": 700} {
		if worth[name] != want {
			t.Errorf("%s = %v; want %v", name, worth[name], want)
		}
	}
	for _, name := range []string{"accounts", "cards", "people", "investments", "loans"} {
		sum += worth[name].(float64)
	}
	if worth["loans"].(float64) >= -400000 || worth["total"] != sum {
		t.Errorf("worth = %v", worth)
	}

	other := w.newUser("ravi")
	other.send("PUT", path, loan, 400) // no payment amount
	other.send("POST", path+"/disbursements", map[string]any{"date": "2026-12-24", "amount": "1"}, 400)
	if got := get(); got["borrowed"] != 465000.0 {
		t.Errorf("changed from another ledger: %v", got)
	}
}
