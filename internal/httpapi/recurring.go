package httpapi

import (
	"net/http"
	"strings"
	"time"

	"budget-manager/internal/domain"
	"budget-manager/internal/service"
)

type amountJSON struct {
	From   string `json:"from"`
	Amount int64  `json:"amount"`
}

type ruleJSON struct {
	ID           int64        `json:"id"`
	Name         string       `json:"name"`
	Kind         string       `json:"kind"`
	AccountID    int64        `json:"accountId"`
	CategoryID   int64        `json:"categoryId,omitempty"`
	InvestmentID int64        `json:"investmentId,omitempty"`
	LoanID       int64        `json:"loanId,omitempty"`
	EveryMonths  int          `json:"everyMonths"`
	StartsOn     string       `json:"startsOn"`
	EndsOn       string       `json:"endsOn,omitempty"`
	AutoPost     bool         `json:"autoPost"`
	Amounts      []amountJSON `json:"amounts"`
}

func (s *Server) listRecurring(w http.ResponseWriter, r *http.Request, session service.Session) {
	rules, err := s.recurring.List(r.Context(), session)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := make([]ruleJSON, len(rules))
	for i, rule := range rules {
		out[i] = ruleJSON{
			ID: rule.ID, Name: rule.Name, Kind: string(rule.Kind), AccountID: rule.AccountID,
			CategoryID: rule.CategoryID, InvestmentID: rule.InvestmentID, LoanID: rule.LoanID, EveryMonths: rule.EveryMonths,
			StartsOn: rule.StartsOn.Format(time.DateOnly), AutoPost: rule.AutoPost,
			Amounts: make([]amountJSON, len(rule.Amounts)),
		}
		if rule.EndsOn != nil {
			out[i].EndsOn = rule.EndsOn.Format(time.DateOnly)
		}
		for j, a := range rule.Amounts {
			out[i].Amounts[j] = amountJSON{a.From.Format(time.DateOnly), int64(a.Amount)}
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func readRule(w http.ResponseWriter, r *http.Request) (domain.RecurringRule, error) {
	var body struct {
		Name, Kind, Amount, StartsOn, EndsOn        string
		AccountID, CategoryID, InvestmentID, LoanID int64
		EveryMonths                                 int
		AutoPost                                    bool
	}
	if err := readJSON(w, r, &body); err != nil {
		return domain.RecurringRule{}, err
	}
	first, err := parseAmountFrom(body.Amount, body.StartsOn)
	if err != nil {
		return domain.RecurringRule{}, err
	}
	rule := domain.RecurringRule{
		Name: strings.TrimSpace(body.Name), Kind: domain.EntryKind(body.Kind), AccountID: body.AccountID,
		CategoryID: body.CategoryID, InvestmentID: body.InvestmentID, LoanID: body.LoanID, EveryMonths: body.EveryMonths, StartsOn: first.From,
		AutoPost: body.AutoPost, Amounts: []domain.AmountFrom{first},
	}
	if body.EndsOn != "" {
		endsOn, err := parseDate(body.EndsOn)
		if err != nil {
			return domain.RecurringRule{}, err
		}
		rule.EndsOn = &endsOn
	}
	return rule, nil
}

func (s *Server) addRecurring(w http.ResponseWriter, r *http.Request, session service.Session) {
	rule, err := readRule(w, r)
	var id int64
	if err == nil {
		id, err = s.recurring.Add(r.Context(), session, rule)
	}
	s.created(w, r, id, err)
}

func (s *Server) changeRecurring(w http.ResponseWriter, r *http.Request, session service.Session) {
	rule, err := readRule(w, r)
	if err == nil {
		rule.ID, err = pathID(r)
	}
	if err == nil {
		err = s.recurring.Change(r.Context(), session, rule)
	}
	s.done(w, r, err)
}

func (s *Server) changeRecurringAmount(w http.ResponseWriter, r *http.Request, session service.Session) {
	var body struct{ From, Amount string }
	id, err := pathID(r)
	if err == nil {
		err = readJSON(w, r, &body)
	}
	var amount domain.AmountFrom
	if err == nil {
		amount, err = parseAmountFrom(body.Amount, body.From)
	}
	if err == nil {
		err = s.recurring.ChangeAmount(r.Context(), session, id, amount)
	}
	s.done(w, r, err)
}

func (s *Server) endRecurring(w http.ResponseWriter, r *http.Request, session service.Session) {
	var body struct{ EndsOn string }
	id, err := pathID(r)
	if err == nil {
		err = readJSON(w, r, &body)
	}
	var endsOn time.Time
	if err == nil {
		endsOn, err = parseDate(body.EndsOn)
	}
	if err == nil {
		err = s.recurring.End(r.Context(), session, id, endsOn)
	}
	s.done(w, r, err)
}

type pendingJSON struct {
	RuleID   int64  `json:"ruleId"`
	Name     string `json:"name"`
	DueOn    string `json:"dueOn"`
	Expected int64  `json:"expected"`
}

func (s *Server) listPending(w http.ResponseWriter, r *http.Request, session service.Session) {
	items, err := s.recurring.Pending(r.Context(), session)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := make([]pendingJSON, len(items))
	for i, p := range items {
		out[i] = pendingJSON{p.RuleID, p.Name, p.DueOn.Format(time.DateOnly), int64(p.Expected)}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) confirmPending(w http.ResponseWriter, r *http.Request, session service.Session) {
	var body struct{ Amount string }
	occurrence, err := pathOccurrence(r)
	if err == nil {
		err = readJSON(w, r, &body)
	}
	var amount domain.Rupees
	if err == nil {
		amount, err = domain.ParseRupees(body.Amount)
	}
	if err == nil {
		err = s.recurring.Confirm(r.Context(), session, occurrence, amount)
	}
	s.done(w, r, err)
}

func (s *Server) skipPending(w http.ResponseWriter, r *http.Request, session service.Session) {
	occurrence, err := pathOccurrence(r)
	if err == nil {
		err = s.recurring.Skip(r.Context(), session, occurrence)
	}
	s.done(w, r, err)
}

func pathOccurrence(r *http.Request) (domain.Occurrence, error) {
	id, err := pathID(r)
	if err != nil {
		return domain.Occurrence{}, err
	}
	dueOn, err := parseDate(r.PathValue("date"))
	return domain.Occurrence{RuleID: id, DueOn: dueOn}, err
}

func parseAmountFrom(amount, from string) (domain.AmountFrom, error) {
	rupees, err := domain.ParseRupees(amount)
	if err != nil {
		return domain.AmountFrom{}, err
	}
	date, err := parseDate(from)
	return domain.AmountFrom{From: date, Amount: rupees}, err
}
