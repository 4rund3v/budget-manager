package httpapi

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"strings"
	"time"

	"budget-manager/internal/domain"
	"budget-manager/internal/service"
)

// export downloads the selected entries as a CSV file that opens in a spreadsheet.
func (s *Server) export(w http.ResponseWriter, r *http.Request, session service.Session) {
	filter, err := readFilter(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	ctx := r.Context()
	entries, err := s.ledger.Entries(ctx, session, filter)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	names, err := s.names(r, session)
	if err != nil {
		s.fail(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="budget.csv"`)
	w.Header().Set("Cache-Control", "no-store")
	// The byte order mark tells Excel that the file is UTF-8.
	if _, err := w.Write([]byte("\ufeff")); err != nil {
		return // the client has gone
	}
	out := csv.NewWriter(w)
	rows := [][]string{{"Date", "Month", "Kind", "Amount", "Category", "Part of", "Account", "To account", "Person", "Event", "Investment", "Paid by", "Note"}}
	for _, e := range entries {
		rows = append(rows, []string{
			e.OccurredOn.Format(time.DateOnly), e.BudgetMonth.String(), string(e.Kind), strconv.FormatInt(int64(e.Amount), 10),
			cell(names.categories[e.CategoryID]), cell(names.groups[e.CategoryID]), cell(names.accounts[e.AccountID]), cell(names.accounts[e.ToAccountID]),
			cell(names.people[e.PersonID]), cell(names.events[e.EventID]), cell(names.investments[e.InvestmentID]), e.PaymentMethod, cell(e.Note),
		})
	}
	if err := out.WriteAll(rows); err != nil {
		s.log.WarnContext(ctx, "export was cut short", "error", err)
	}
}

type nameLists struct{ categories, groups, accounts, people, events, investments map[int64]string }

func (s *Server) names(r *http.Request, session service.Session) (nameLists, error) {
	ctx := r.Context()
	n := nameLists{map[int64]string{}, map[int64]string{}, map[int64]string{}, map[int64]string{}, map[int64]string{}, map[int64]string{}}
	categories, err := s.ledger.Categories(ctx, session)
	if err != nil {
		return n, err
	}
	for _, c := range categories {
		n.categories[c.ID] = c.Name
	}
	for _, c := range categories {
		n.groups[c.ID] = n.categories[c.ParentID]
	}
	accounts, err := s.ledger.Accounts(ctx, session)
	if err != nil {
		return n, err
	}
	for _, a := range accounts {
		n.accounts[a.ID] = a.Name
	}
	people, err := s.ledger.People(ctx, session)
	if err != nil {
		return n, err
	}
	for _, p := range people {
		n.people[p.ID] = p.Name
	}
	events, err := s.ledger.Events(ctx, session)
	if err != nil {
		return n, err
	}
	for _, e := range events {
		n.events[e.ID] = e.Name
	}
	_, investments, err := s.savings.Overview(ctx, session)
	if err != nil {
		return n, err
	}
	for _, i := range investments {
		n.investments[i.ID] = i.Name
	}
	return n, nil
}

// cell stops a spreadsheet from running text that looks like a formula.
func cell(text string) string {
	if text != "" && strings.ContainsRune("=+-@\t\r", rune(text[0])) {
		return "'" + text
	}
	return text
}

// readFilter reads which entries are wanted. "month" is short for the same "from" and "to".
func readFilter(r *http.Request) (domain.EntryFilter, error) {
	query := r.URL.Query()
	var f domain.EntryFilter
	from, to := query.Get("from"), query.Get("to")
	if month := query.Get("month"); month != "" {
		from, to = month, month
	}
	for _, m := range []struct {
		text string
		into *domain.BudgetMonth
	}{{from, &f.From}, {to, &f.To}} {
		if m.text == "" {
			continue
		}
		month, err := domain.ParseBudgetMonth(m.text)
		if err != nil {
			return f, err
		}
		*m.into = month
	}
	for name, into := range map[string]*int64{"category": &f.CategoryID, "person": &f.PersonID, "event": &f.EventID, "investment": &f.InvestmentID, "loan": &f.LoanID} {
		text := query.Get(name)
		if text == "" {
			continue
		}
		id, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return f, domain.ValidationError(name + " must be a number")
		}
		*into = id
	}
	if f == (domain.EntryFilter{}) {
		return f, domain.ValidationError("choose a month, category, person or event")
	}
	return f, nil
}
