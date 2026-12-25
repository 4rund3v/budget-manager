package httpapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"budget-manager/internal/domain"
	"budget-manager/internal/service"
)

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var body struct{ Username, Password string }
	if err := readJSON(w, r, &body); err != nil {
		s.fail(w, r, err)
		return
	}
	token, err := s.auth.Login(r.Context(), body.Username, body.Password)
	switch {
	case err == nil:
		s.metrics.logins.WithLabelValues("success").Inc()
	case errors.Is(err, service.ErrBadLogin), errors.Is(err, service.ErrTooManyAttempts):
		s.metrics.logins.WithLabelValues("rejected").Inc()
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	setCookie(w, token, int(service.SessionLifetime.Seconds()))
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(cookieName); err == nil {
		if err := s.auth.Logout(r.Context(), cookie.Value); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	setCookie(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}

func setCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: value, Path: "/", MaxAge: maxAge,
		Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
}

type accountJSON struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Type           string `json:"type"`
	OpeningBalance int64  `json:"openingBalance"`
	OpenedOn       string `json:"openedOn"`
	StatementDay   *int16 `json:"statementDay"`
	DueDay         *int16 `json:"dueDay"`
	Archived       bool   `json:"archived"`
	Balance        int64  `json:"balance"`
}

func (s *Server) listAccounts(w http.ResponseWriter, r *http.Request, session service.Session) {
	accounts, err := s.ledger.Accounts(r.Context(), session)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := make([]accountJSON, len(accounts))
	for i, a := range accounts {
		out[i] = accountJSON{
			a.ID, a.Name, a.Type, int64(a.OpeningBalance), a.OpenedOn.Format(time.DateOnly),
			a.StatementDay, a.DueDay, a.Archived, int64(a.Balance),
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) addAccount(w http.ResponseWriter, r *http.Request, session service.Session) {
	var body struct {
		Name, Type, OpenedOn string
		OpeningBalance       int64
		StatementDay, DueDay *int16
	}
	if err := readJSON(w, r, &body); err != nil {
		s.fail(w, r, err)
		return
	}
	openedOn, err := parseDate(body.OpenedOn)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	id, err := s.ledger.AddAccount(r.Context(), session, domain.Account{
		Name: strings.TrimSpace(body.Name), Type: body.Type, OpeningBalance: domain.Rupees(body.OpeningBalance),
		OpenedOn: openedOn, StatementDay: body.StatementDay, DueDay: body.DueDay,
	})
	s.created(w, r, id, err)
}

type categoryJSON struct {
	ID       int64  `json:"id"`
	ParentID int64  `json:"parentId,omitempty"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	IsSalary bool   `json:"isSalary"`
	IsLoan   bool   `json:"isLoan"`
	Archived bool   `json:"archived"`
	// NameIsFixed means that the category cannot be renamed.
	NameIsFixed bool `json:"nameIsFixed"`
}

func (s *Server) listCategories(w http.ResponseWriter, r *http.Request, session service.Session) {
	categories, err := s.ledger.Categories(r.Context(), session)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := make([]categoryJSON, len(categories))
	for i, c := range categories {
		out[i] = categoryJSON{c.ID, c.ParentID, c.Name, string(c.Kind), c.IsSalary, c.IsLoan, c.Archived, c.NameIsFixed()}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) addCategory(w http.ResponseWriter, r *http.Request, session service.Session) {
	var body struct {
		Name, Kind string
		IsSalary   bool
		ParentID   int64
	}
	if err := readJSON(w, r, &body); err != nil {
		s.fail(w, r, err)
		return
	}
	id, err := s.ledger.AddCategory(r.Context(), session, domain.Category{
		Name: strings.TrimSpace(body.Name), Kind: domain.EntryKind(body.Kind), IsSalary: body.IsSalary, ParentID: body.ParentID,
	})
	s.created(w, r, id, err)
}

// removeCategory takes the category that gets the entries as "moveTo" in the query.
func (s *Server) removeCategory(w http.ResponseWriter, r *http.Request, session service.Session) {
	id, err := pathID(r)
	var moveTo int64
	if to := r.URL.Query().Get("moveTo"); err == nil && to != "" {
		if moveTo, err = strconv.ParseInt(to, 10, 64); err != nil {
			err = domain.ErrInvalidReference
		}
	}
	if err == nil {
		err = s.ledger.RemoveCategory(r.Context(), session, id, moveTo)
	}
	s.done(w, r, err)
}

func (s *Server) changeCategory(w http.ResponseWriter, r *http.Request, session service.Session) {
	var body struct {
		Name     string
		ParentID int64
	}
	id, err := pathID(r)
	if err == nil {
		err = readJSON(w, r, &body)
	}
	if err == nil {
		err = s.ledger.ChangeCategory(r.Context(), session, id, strings.TrimSpace(body.Name), body.ParentID)
	}
	s.done(w, r, err)
}

type entryJSON struct {
	ID            int64  `json:"id"`
	Kind          string `json:"kind"`
	Amount        int64  `json:"amount"`
	AccountID     int64  `json:"accountId"`
	ToAccountID   int64  `json:"toAccountId,omitempty"`
	CategoryID    int64  `json:"categoryId,omitempty"`
	PaymentMethod string `json:"paymentMethod"`
	Date          string `json:"date"`
	Month         string `json:"month"`
	Note          string `json:"note"`
	PersonID      int64  `json:"personId,omitempty"`
	EventID       int64  `json:"eventId,omitempty"`
	InvestmentID  int64  `json:"investmentId,omitempty"`
	LoanID        int64  `json:"loanId,omitempty"`
}

func (s *Server) listEntries(w http.ResponseWriter, r *http.Request, session service.Session) {
	filter, err := readFilter(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	entries, err := s.ledger.Entries(r.Context(), session, filter)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := make([]entryJSON, len(entries))
	for i, e := range entries {
		out[i] = entryJSON{
			e.ID, string(e.Kind), int64(e.Amount), e.AccountID, e.ToAccountID, e.CategoryID,
			e.PaymentMethod, e.OccurredOn.Format(time.DateOnly), e.BudgetMonth.String(), e.Note,
			e.PersonID, e.EventID, e.InvestmentID, e.LoanID,
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) addEntry(w http.ResponseWriter, r *http.Request, session service.Session) {
	entry, err := readEntry(w, r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	id, err := s.ledger.AddEntry(r.Context(), session, entry)
	s.created(w, r, id, err)
}

func (s *Server) changeEntry(w http.ResponseWriter, r *http.Request, session service.Session) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	entry, err := readEntry(w, r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	entry.ID = id
	s.done(w, r, s.ledger.ChangeEntry(r.Context(), session, entry))
}

func (s *Server) removeEntry(w http.ResponseWriter, r *http.Request, session service.Session) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.done(w, r, s.ledger.RemoveEntry(r.Context(), session, id))
}

// readEntry reads an entry. The amount is text such as "99.50" so that rounding happens
// in one place, and an adjustment may start with a minus sign. An empty month means the default.
func readEntry(w http.ResponseWriter, r *http.Request) (domain.EntryRecord, error) {
	var body struct {
		Kind, Amount, PaymentMethod, Date, Month, Note, ClientKey                   string
		AccountID, ToAccountID, CategoryID, PersonID, EventID, InvestmentID, LoanID int64
	}
	if err := readJSON(w, r, &body); err != nil {
		return domain.EntryRecord{}, err
	}
	kind := domain.EntryKind(body.Kind)
	text, negative := body.Amount, false
	if kind == domain.Adjustment {
		text, negative = strings.CutPrefix(strings.TrimSpace(text), "-")
	}
	amount, err := domain.ParseRupees(text)
	if err != nil {
		return domain.EntryRecord{}, err
	}
	if negative {
		amount = -amount
	}
	date, err := parseDate(body.Date)
	if err != nil {
		return domain.EntryRecord{}, err
	}
	var month domain.BudgetMonth
	if body.Month != "" {
		if month, err = domain.ParseBudgetMonth(body.Month); err != nil {
			return domain.EntryRecord{}, err
		}
	}
	return domain.EntryRecord{
		Entry: domain.Entry{
			Kind: kind, Amount: amount, AccountID: body.AccountID,
			ToAccountID: body.ToAccountID, CategoryID: body.CategoryID, InvestmentID: body.InvestmentID, LoanID: body.LoanID,
		},
		PaymentMethod: body.PaymentMethod, OccurredOn: date, BudgetMonth: month,
		Note: strings.TrimSpace(body.Note), ClientKey: body.ClientKey,
		PersonID: body.PersonID, EventID: body.EventID,
	}, nil
}

type totalsJSON struct {
	Month   string `json:"month"`
	Income  int64  `json:"income"`
	Expense int64  `json:"expense"`
	Saved   int64  `json:"saved"`
	Net     int64  `json:"net"`
}

func toTotalsJSON(month domain.BudgetMonth, t domain.Totals) totalsJSON {
	return totalsJSON{month.String(), int64(t.Income), int64(t.Expense), int64(t.Saved), int64(t.Net())}
}

type categoryTotalJSON struct {
	CategoryID int64               `json:"categoryId"`
	Name       string              `json:"name"`
	Amount     int64               `json:"amount"`
	Within     []categoryTotalJSON `json:"within"`
}

func toCategoryTotals(totals []domain.CategoryTotal) []categoryTotalJSON {
	out := make([]categoryTotalJSON, len(totals))
	for i, c := range totals {
		out[i] = categoryTotalJSON{c.CategoryID, c.Name, int64(c.Amount), toCategoryTotals(c.Within)}
	}
	return out
}

func (s *Server) report(w http.ResponseWriter, r *http.Request, session service.Session) {
	month, err := domain.ParseBudgetMonth(r.URL.Query().Get("month"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	report, err := s.ledger.Report(r.Context(), session, month)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := struct {
		Totals     totalsJSON          `json:"totals"`
		Categories []categoryTotalJSON `json:"categories"`
		Trend      []totalsJSON        `json:"trend"`
	}{
		toTotalsJSON(report.Month, report.Totals),
		toCategoryTotals(report.Categories),
		make([]totalsJSON, len(report.Trend)),
	}
	for i, t := range report.Trend {
		out.Trend[i] = toTotalsJSON(t.Month, t.Totals)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) created(w http.ResponseWriter, r *http.Request, id int64, err error) {
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]int64{"id": id})
}

func (s *Server) done(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseDate(text string) (time.Time, error) {
	date, err := time.Parse(time.DateOnly, text)
	if err != nil {
		return time.Time{}, domain.ValidationError("date must look like 2027-01-31")
	}
	return date, nil
}
