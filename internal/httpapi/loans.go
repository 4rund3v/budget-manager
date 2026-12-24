package httpapi

import (
	"math"
	"net/http"
	"strings"
	"time"

	"budget-manager/internal/domain"
	"budget-manager/internal/service"
)

type installmentJSON struct {
	Date     string `json:"date"`
	Payment  int64  `json:"payment"`
	Interest int64  `json:"interest"`
	Owed     int64  `json:"owed"`
}

type datedAmountJSON struct {
	Date   string `json:"date"`
	Amount int64  `json:"amount"`
}

type loanJSON struct {
	ID             int64             `json:"id"`
	Name           string            `json:"name"`
	Lender         string            `json:"lender"`
	Rate           float64           `json:"rate"`
	Payment        int64             `json:"payment"`
	EveryMonths    int               `json:"everyMonths"`
	FirstPaymentOn string            `json:"firstPaymentOn"`
	Disbursements  []datedAmountJSON `json:"disbursements"`
	Borrowed       int64             `json:"borrowed"`
	Paid           int64             `json:"paid"`
	InterestPaid   int64             `json:"interestPaid"`
	Principal      int64             `json:"principal"`
	Interest       int64             `json:"interest"`
	Owed           int64             `json:"owed"`
	InterestLeft   int64             `json:"interestLeft"`
	NeverEnds      bool              `json:"neverEnds"`
	Plan           []installmentJSON `json:"plan"`
}

func (s *Server) listLoans(w http.ResponseWriter, r *http.Request, session service.Session) {
	loans, err := s.loans.List(r.Context(), session)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := make([]loanJSON, len(loans))
	for i, l := range loans {
		out[i] = loanJSON{
			ID: l.ID, Name: l.Name, Lender: l.Lender, Rate: float64(l.Rate) / 100, Payment: int64(l.Payment),
			EveryMonths: l.EveryMonths, FirstPaymentOn: l.FirstPaymentOn.Format(time.DateOnly),
			Disbursements: make([]datedAmountJSON, len(l.Disbursements)),
			Borrowed:      int64(l.Borrowed), Paid: int64(l.Paid), InterestPaid: int64(l.InterestPaid),
			Principal: int64(l.Principal), Interest: int64(l.Interest), Owed: int64(l.Owed()),
			NeverEnds: l.NeverEnds, Plan: make([]installmentJSON, len(l.Plan)),
		}
		for j, d := range l.Disbursements {
			out[i].Disbursements[j] = datedAmountJSON{d.On.Format(time.DateOnly), int64(d.Amount)}
		}
		for j, p := range l.Plan {
			out[i].Plan[j] = installmentJSON{p.On.Format(time.DateOnly), int64(p.Payment), int64(p.Interest), int64(p.Owed)}
			out[i].InterestLeft += int64(p.Interest)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

type loanBody struct {
	Name, Lender, FirstPaymentOn, BorrowedOn string
	// Rate is a yearly percentage, such as 10.5.
	Rate              float64
	Payment, Borrowed int64
	EveryMonths       int
	// Payments is how many there will be, used when Payment is left out.
	Payments int
}

func readLoan(w http.ResponseWriter, r *http.Request) (domain.Loan, loanBody, error) {
	var body loanBody
	if err := readJSON(w, r, &body); err != nil {
		return domain.Loan{}, body, err
	}
	first, err := parseDate(body.FirstPaymentOn)
	return domain.Loan{
		Name: strings.TrimSpace(body.Name), Lender: strings.TrimSpace(body.Lender), Rate: int(math.Round(body.Rate * 100)),
		Payment: domain.Rupees(body.Payment), EveryMonths: body.EveryMonths, FirstPaymentOn: first,
	}, body, err
}

func (s *Server) addLoan(w http.ResponseWriter, r *http.Request, session service.Session) {
	loan, body, err := readLoan(w, r)
	var borrowedOn time.Time
	if err == nil {
		borrowedOn, err = parseDate(body.BorrowedOn)
	}
	if err == nil && (body.Borrowed <= 0 || body.Borrowed > int64(domain.MaxAmount)) {
		err = domain.ErrInvalidAmount
	}
	var id int64
	if err == nil {
		loan.Disbursements = []domain.DatedAmount{{On: borrowedOn, Amount: domain.Rupees(body.Borrowed)}}
		id, err = s.loans.Add(r.Context(), session, loan, body.Payments)
	}
	s.created(w, r, id, err)
}

func (s *Server) changeLoan(w http.ResponseWriter, r *http.Request, session service.Session) {
	loan, _, err := readLoan(w, r)
	if err == nil {
		loan.ID, err = pathID(r)
	}
	if err == nil {
		err = s.loans.Change(r.Context(), session, loan)
	}
	s.done(w, r, err)
}

func (s *Server) disburseLoan(w http.ResponseWriter, r *http.Request, session service.Session) {
	var body struct{ Date, Amount string }
	id, err := pathID(r)
	if err == nil {
		err = readJSON(w, r, &body)
	}
	var from domain.AmountFrom
	if err == nil {
		from, err = parseAmountFrom(body.Amount, body.Date)
	}
	if err == nil {
		err = s.loans.Disburse(r.Context(), session, id, domain.DatedAmount{On: from.From, Amount: from.Amount})
	}
	s.done(w, r, err)
}

func (s *Server) worth(w http.ResponseWriter, r *http.Request, session service.Session) {
	worth, err := service.NetWorth(r.Context(), session, s.ledger, s.savings, s.loans)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{
		"accounts": int64(worth.Accounts), "investments": int64(worth.Investments), "people": int64(worth.People),
		"cards": int64(worth.Cards), "loans": int64(worth.Loans), "total": int64(worth.Total()), "others": int64(worth.Others),
	})
}
