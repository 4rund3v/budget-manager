package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"budget-manager/internal/domain"
	"budget-manager/internal/service"
)

type periodJSON struct {
	StartsOn string `json:"startsOn"`
	EndsOn   string `json:"endsOn"`
	Planned  int64  `json:"planned"`
	Saved    int64  `json:"saved"`
	Open     bool   `json:"open"`
}

type makeUpJSON struct {
	Now     int64 `json:"now"`
	Monthly int64 `json:"monthly"`
	Months  int   `json:"months"`
	Cost    int64 `json:"cost"`
}

type pathJSON struct {
	Date     string `json:"date"`
	Needed   int64  `json:"needed"`
	Expected int64  `json:"expected"`
}

type partJSON struct {
	InvestmentID   int64   `json:"investmentId"`
	Name           string  `json:"name"`
	ExpectedReturn float64 `json:"expectedReturn"`
	Value          int64   `json:"value"`
	Monthly        int64   `json:"monthly"`
	Expected       int64   `json:"expected"`
	Growth         int64   `json:"growth"`
}

type outlookJSON struct {
	GoalID       int64             `json:"goalId"`
	Name         string            `json:"name"`
	Frequency    string            `json:"frequency"`
	TargetAmount int64             `json:"targetAmount"`
	TargetDate   string            `json:"targetDate,omitempty"`
	Value        int64             `json:"value"`
	Parts        []partJSON        `json:"parts"`
	Periods      []periodJSON      `json:"periods"`
	Behind       int64             `json:"behind"`
	MakeUp       makeUpJSON        `json:"makeUp"`
	Pace         int64             `json:"pace"`
	PaceIsPlan   bool              `json:"paceIsPlan"`
	Needed       int64             `json:"needed"`
	Expected     int64             `json:"expected"`
	Short        int64             `json:"short"`
	History      []datedAmountJSON `json:"history"`
	Path         []pathJSON        `json:"path"`
	Plan         []datedAmountJSON `json:"plan"`
}

func (s *Server) goalInsights(w http.ResponseWriter, r *http.Request, session service.Session) {
	outlooks, err := s.savings.Outlooks(r.Context(), session)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := make([]outlookJSON, len(outlooks))
	for i, o := range outlooks {
		out[i] = outlookJSON{
			GoalID: o.ID, Name: o.Name, Frequency: o.Frequency, TargetAmount: int64(o.TargetAmount),
			Parts: make([]partJSON, len(o.Parts)), Value: int64(o.Value),
			Periods: make([]periodJSON, len(o.Periods)), Behind: int64(o.Behind), Pace: int64(o.Pace), PaceIsPlan: o.PaceIsPlan,
			Needed: int64(o.Needed), Expected: int64(o.Expected), Short: int64(o.TargetAmount - o.Expected),
			History: make([]datedAmountJSON, len(o.History)), Path: make([]pathJSON, len(o.Path)), Plan: make([]datedAmountJSON, len(o.Plan)),
			MakeUp: makeUpJSON{int64(o.MakeUp.Now), int64(o.MakeUp.Monthly), o.MakeUp.Months, int64(o.MakeUp.Cost)},
		}
		if o.TargetDate != nil {
			out[i].TargetDate = o.TargetDate.Format(time.DateOnly)
		}
		for n, p := range o.Parts {
			out[i].Parts[n] = partJSON{p.Investment.ID, p.Investment.Name, float64(p.Investment.ExpectedReturn) / 100, int64(p.Value), int64(p.Monthly), int64(p.Expected), int64(p.Growth)}
		}
		for n, p := range o.Periods {
			out[i].Periods[n] = periodJSON{p.StartsOn.Format(time.DateOnly), p.EndsOn.Format(time.DateOnly), int64(p.Planned), int64(p.Saved), p.Open}
		}
		for n, h := range o.History {
			out[i].History[n] = datedAmountJSON{h.On.Format(time.DateOnly), int64(h.Amount)}
		}
		for n, p := range o.Plan {
			out[i].Plan[n] = datedAmountJSON{p.On.Format(time.DateOnly), int64(p.Amount)}
		}
		for n, p := range o.Path {
			out[i].Path[n] = pathJSON{p.On.Format(time.DateOnly), int64(p.Needed), int64(p.Expected)}
		}
	}
	writeJSON(w, http.StatusOK, out)
}

type changeJSON struct {
	CategoryID int64        `json:"categoryId"`
	Name       string       `json:"name"`
	Amount     int64        `json:"amount"`
	Previous   int64        `json:"previous"`
	Average    int64        `json:"average"`
	Within     []changeJSON `json:"within"`
}

func toChanges(changes []domain.CategoryChange) []changeJSON {
	out := make([]changeJSON, len(changes))
	for i, c := range changes {
		out[i] = changeJSON{c.CategoryID, c.Name, int64(c.Amount), int64(c.Previous), int64(c.Average), toChanges(c.Within)}
	}
	return out
}

type monthSpendingJSON struct {
	totalsJSON
	Fixed    int64 `json:"fixed"`
	Variable int64 `json:"variable"`
}

func (s *Server) spendingInsights(w http.ResponseWriter, r *http.Request, session service.Session) {
	month, err := domain.ParseBudgetMonth(r.URL.Query().Get("month"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	insights, err := s.ledger.SpendingInsights(r.Context(), session, month)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := struct {
		Unfinished bool                `json:"unfinished"`
		Categories []changeJSON        `json:"categories"`
		Months     []monthSpendingJSON `json:"months"`
	}{insights.Unfinished, toChanges(insights.Categories), make([]monthSpendingJSON, len(insights.Months))}
	for i, m := range insights.Months {
		out.Months[i] = monthSpendingJSON{toTotalsJSON(m.Month, m.Totals), int64(m.Fixed), int64(m.Expense - m.Fixed)}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) yearReport(w http.ResponseWriter, r *http.Request, session service.Session) {
	year, err := strconv.Atoi(r.URL.Query().Get("year"))
	if err != nil || year < 2000 || year > 2200 {
		s.fail(w, r, domain.ValidationError("year must look like 2027"))
		return
	}
	report, err := s.ledger.YearReport(r.Context(), session, year)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	totals := report.Totals
	out := struct {
		Income     int64               `json:"income"`
		Expense    int64               `json:"expense"`
		Saved      int64               `json:"saved"`
		Net        int64               `json:"net"`
		Categories []categoryTotalJSON `json:"categories"`
		Months     []totalsJSON        `json:"months"`
	}{int64(totals.Income), int64(totals.Expense), int64(totals.Saved), int64(totals.Net()), toCategoryTotals(report.Categories), make([]totalsJSON, len(report.Months))}
	for i, m := range report.Months {
		out.Months[i] = toTotalsJSON(m.Month, m.Totals)
	}
	writeJSON(w, http.StatusOK, out)
}
