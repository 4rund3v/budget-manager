package httpapi

import (
	"net/http"
	"strings"
	"time"

	"budget-manager/internal/domain"
	"budget-manager/internal/service"
)

func (s *Server) changeAccount(w http.ResponseWriter, r *http.Request, session service.Session) {
	var body struct {
		Name                 string
		StatementDay, DueDay *int16
		Archived             bool
	}
	id, err := pathID(r)
	if err == nil {
		err = readJSON(w, r, &body)
	}
	if err == nil {
		err = s.ledger.ChangeAccount(r.Context(), session, domain.Account{
			ID: id, Name: strings.TrimSpace(body.Name), StatementDay: body.StatementDay, DueDay: body.DueDay, Archived: body.Archived,
		})
	}
	s.done(w, r, err)
}

type personJSON struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	OpeningBalance int64  `json:"openingBalance"`
	Balance        int64  `json:"balance"`
}

func (s *Server) listPeople(w http.ResponseWriter, r *http.Request, session service.Session) {
	people, err := s.ledger.People(r.Context(), session)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := make([]personJSON, len(people))
	for i, p := range people {
		out[i] = personJSON{p.ID, p.Name, int64(p.OpeningBalance), int64(p.Balance)}
	}
	writeJSON(w, http.StatusOK, out)
}

func readPerson(w http.ResponseWriter, r *http.Request) (domain.Person, error) {
	var body struct {
		Name           string
		OpeningBalance int64
	}
	err := readJSON(w, r, &body)
	return domain.Person{Name: strings.TrimSpace(body.Name), OpeningBalance: domain.Rupees(body.OpeningBalance)}, err
}

func (s *Server) addPerson(w http.ResponseWriter, r *http.Request, session service.Session) {
	person, err := readPerson(w, r)
	var id int64
	if err == nil {
		id, err = s.ledger.AddPerson(r.Context(), session, person)
	}
	s.created(w, r, id, err)
}

func (s *Server) changePerson(w http.ResponseWriter, r *http.Request, session service.Session) {
	person, err := readPerson(w, r)
	if err == nil {
		person.ID, err = pathID(r)
	}
	if err == nil {
		err = s.ledger.ChangePerson(r.Context(), session, person)
	}
	s.done(w, r, err)
}

type eventJSON struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	StartsOn string `json:"startsOn"`
	EndsOn   string `json:"endsOn,omitempty"`
	Income   int64  `json:"income"`
	Expense  int64  `json:"expense"`
}

func (s *Server) listEvents(w http.ResponseWriter, r *http.Request, session service.Session) {
	events, err := s.ledger.Events(r.Context(), session)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := make([]eventJSON, len(events))
	for i, e := range events {
		out[i] = eventJSON{
			ID: e.ID, Name: e.Name, StartsOn: e.StartsOn.Format(time.DateOnly),
			Income: int64(e.Totals.Income), Expense: int64(e.Totals.Expense),
		}
		if e.EndsOn != nil {
			out[i].EndsOn = e.EndsOn.Format(time.DateOnly)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func readEvent(w http.ResponseWriter, r *http.Request) (domain.Event, error) {
	var body struct{ Name, StartsOn, EndsOn string }
	if err := readJSON(w, r, &body); err != nil {
		return domain.Event{}, err
	}
	startsOn, err := parseDate(body.StartsOn)
	if err != nil {
		return domain.Event{}, err
	}
	event := domain.Event{Name: strings.TrimSpace(body.Name), StartsOn: startsOn}
	if body.EndsOn != "" {
		endsOn, err := parseDate(body.EndsOn)
		if err != nil {
			return domain.Event{}, err
		}
		event.EndsOn = &endsOn
	}
	return event, nil
}

func (s *Server) addEvent(w http.ResponseWriter, r *http.Request, session service.Session) {
	event, err := readEvent(w, r)
	var id int64
	if err == nil {
		id, err = s.ledger.AddEvent(r.Context(), session, event)
	}
	s.created(w, r, id, err)
}

func (s *Server) changeEvent(w http.ResponseWriter, r *http.Request, session service.Session) {
	event, err := readEvent(w, r)
	if err == nil {
		event.ID, err = pathID(r)
	}
	if err == nil {
		err = s.ledger.ChangeEvent(r.Context(), session, event)
	}
	s.done(w, r, err)
}

func (s *Server) eventSpending(w http.ResponseWriter, r *http.Request, session service.Session) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	totals, err := s.ledger.EventSpending(r.Context(), session, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toCategoryTotals(totals))
}

type reminderJSON struct {
	AccountID int64  `json:"accountId"`
	Name      string `json:"name"`
	DueOn     string `json:"dueOn"`
	Amount    int64  `json:"amount"`
	Overdue   bool   `json:"overdue"`
}

func (s *Server) listReminders(w http.ResponseWriter, r *http.Request, session service.Session) {
	reminders, err := s.ledger.Reminders(r.Context(), session)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := make([]reminderJSON, len(reminders))
	for i, m := range reminders {
		out[i] = reminderJSON{m.AccountID, m.Name, m.DueOn.Format(time.DateOnly), int64(m.Amount), m.Overdue}
	}
	writeJSON(w, http.StatusOK, out)
}
