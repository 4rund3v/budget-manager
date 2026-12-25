package httpapi

import (
	"math"
	"net/http"
	"strings"
	"time"

	"budget-manager/internal/domain"
	"budget-manager/internal/service"
)

type targetJSON struct {
	StartsOn string `json:"startsOn"`
	Once     bool   `json:"once"`
	Amount   int64  `json:"amount"`
}

type goalJSON struct {
	ID           int64        `json:"id"`
	PersonID     int64        `json:"personId,omitempty"`
	Name         string       `json:"name"`
	TargetAmount int64        `json:"targetAmount"`
	TargetDate   string       `json:"targetDate,omitempty"`
	Frequency    string       `json:"frequency"`
	Targets      []targetJSON `json:"targets"`
	PeriodStart  string       `json:"periodStart"`
	Planned      int64        `json:"planned"`
	Saved        int64        `json:"saved"`
	Invested     int64        `json:"invested"`
	Value        int64        `json:"value"`
}

type shareJSON struct {
	PersonID int64 `json:"personId"`
	Amount   int64 `json:"amount"`
}

type investmentJSON struct {
	ID              int64  `json:"id"`
	GoalID          int64  `json:"goalId"`
	Name            string `json:"name"`
	Platform        string `json:"platform"`
	OpenedOn        string `json:"openedOn"`
	OpeningInvested int64  `json:"openingInvested"`
	OpeningValue    int64  `json:"openingValue"`
	// ExpectedReturn is a yearly percentage, such as 7.1.
	ExpectedReturn float64     `json:"expectedReturn"`
	PaysInterest   bool        `json:"paysInterest"`
	Archived       bool        `json:"archived"`
	Invested       int64       `json:"invested"`
	Value          int64       `json:"value"`
	ValuedOn       string      `json:"valuedOn"`
	Shares         []shareJSON `json:"shares"`
}

func (s *Server) listSavings(w http.ResponseWriter, r *http.Request, session service.Session) {
	goals, investments, err := s.savings.Overview(r.Context(), session)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := struct {
		Goals       []goalJSON       `json:"goals"`
		Investments []investmentJSON `json:"investments"`
	}{make([]goalJSON, len(goals)), make([]investmentJSON, len(investments))}
	for i, g := range goals {
		out.Goals[i] = goalJSON{
			ID: g.ID, PersonID: g.PersonID, Name: g.Name, TargetAmount: int64(g.TargetAmount), Frequency: g.Frequency,
			Targets: make([]targetJSON, len(g.Targets)), PeriodStart: g.PeriodStart.Format(time.DateOnly),
			Planned: int64(g.Planned), Saved: int64(g.Saved), Invested: int64(g.Invested), Value: int64(g.Value),
		}
		if g.TargetDate != nil {
			out.Goals[i].TargetDate = g.TargetDate.Format(time.DateOnly)
		}
		for j, t := range g.Targets {
			out.Goals[i].Targets[j] = targetJSON{t.StartsOn.Format(time.DateOnly), t.Once, int64(t.Amount)}
		}
	}
	for i, v := range investments {
		out.Investments[i] = investmentJSON{
			v.ID, v.GoalID, v.Name, v.Platform, v.OpenedOn.Format(time.DateOnly), int64(v.OpeningInvested),
			int64(v.OpeningValue), float64(v.ExpectedReturn) / 100, v.PaysInterest, v.Archived, int64(v.Invested), int64(v.Value), v.ValuedOn.Format(time.DateOnly), make([]shareJSON, len(v.Shares)),
		}
		for j, share := range v.Shares {
			out.Investments[i].Shares[j] = shareJSON{share.PersonID, int64(share.Amount)}
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func readGoal(w http.ResponseWriter, r *http.Request) (domain.Goal, error) {
	var body struct {
		Name, TargetDate, Frequency string
		TargetAmount, PersonID      int64
	}
	if err := readJSON(w, r, &body); err != nil {
		return domain.Goal{}, err
	}
	goal := domain.Goal{PersonID: body.PersonID, Name: strings.TrimSpace(body.Name), TargetAmount: domain.Rupees(body.TargetAmount), Frequency: body.Frequency}
	if body.TargetDate != "" {
		date, err := parseDate(body.TargetDate)
		if err != nil {
			return domain.Goal{}, err
		}
		goal.TargetDate = &date
	}
	return goal, nil
}

func (s *Server) addGoal(w http.ResponseWriter, r *http.Request, session service.Session) {
	goal, err := readGoal(w, r)
	var id int64
	if err == nil {
		id, err = s.savings.AddGoal(r.Context(), session, goal)
	}
	s.created(w, r, id, err)
}

func (s *Server) changeGoal(w http.ResponseWriter, r *http.Request, session service.Session) {
	goal, err := readGoal(w, r)
	if err == nil {
		goal.ID, err = pathID(r)
	}
	if err == nil {
		err = s.savings.ChangeGoal(r.Context(), session, goal)
	}
	s.done(w, r, err)
}

func (s *Server) setTarget(w http.ResponseWriter, r *http.Request, session service.Session) {
	var body struct {
		StartsOn, Amount string
		Once             bool
	}
	id, err := pathID(r)
	if err == nil {
		err = readJSON(w, r, &body)
	}
	var from domain.AmountFrom
	if err == nil {
		from, err = parseAmountFrom(body.Amount, body.StartsOn)
	}
	if err == nil {
		err = s.savings.SetTarget(r.Context(), session, id, domain.Target{StartsOn: from.From, Once: body.Once, Amount: from.Amount})
	}
	s.done(w, r, err)
}

// toHundredths converts a percentage to hundredths of a percent.
func toHundredths(percent float64) int { return int(math.Round(percent * 100)) }

func (s *Server) addInvestment(w http.ResponseWriter, r *http.Request, session service.Session) {
	var body struct {
		Name, Platform, OpenedOn              string
		GoalID, OpeningInvested, OpeningValue int64
		ExpectedReturn                        float64
		PaysInterest                          bool
	}
	err := readJSON(w, r, &body)
	var openedOn time.Time
	if err == nil {
		openedOn, err = parseDate(body.OpenedOn)
	}
	var id int64
	if err == nil {
		id, err = s.savings.AddInvestment(r.Context(), session, domain.Investment{
			GoalID: body.GoalID, Name: strings.TrimSpace(body.Name), Platform: strings.TrimSpace(body.Platform), OpenedOn: openedOn,
			OpeningInvested: domain.Rupees(body.OpeningInvested), OpeningValue: domain.Rupees(body.OpeningValue),
			ExpectedReturn: toHundredths(body.ExpectedReturn), PaysInterest: body.PaysInterest,
		})
	}
	s.created(w, r, id, err)
}

func (s *Server) changeInvestment(w http.ResponseWriter, r *http.Request, session service.Session) {
	var body struct {
		Name, Platform                        string
		GoalID, OpeningInvested, OpeningValue int64
		ExpectedReturn                        float64
		PaysInterest, Archived                bool
	}
	id, err := pathID(r)
	if err == nil {
		err = readJSON(w, r, &body)
	}
	if err == nil {
		err = s.savings.ChangeInvestment(r.Context(), session, domain.Investment{
			ID: id, GoalID: body.GoalID, Name: strings.TrimSpace(body.Name), Platform: strings.TrimSpace(body.Platform),
			OpeningInvested: domain.Rupees(body.OpeningInvested), OpeningValue: domain.Rupees(body.OpeningValue), Archived: body.Archived,
			ExpectedReturn: toHundredths(body.ExpectedReturn), PaysInterest: body.PaysInterest,
		})
	}
	s.done(w, r, err)
}

func (s *Server) setValuation(w http.ResponseWriter, r *http.Request, session service.Session) {
	var body struct {
		Date  string
		Value int64
	}
	id, err := pathID(r)
	if err == nil {
		err = readJSON(w, r, &body)
	}
	var date time.Time
	if err == nil {
		date, err = parseDate(body.Date)
	}
	if err == nil {
		err = s.savings.SetValuation(r.Context(), session, domain.Valuation{InvestmentID: id, On: date, Value: domain.Rupees(body.Value)})
	}
	s.done(w, r, err)
}

func (s *Server) addContribution(w http.ResponseWriter, r *http.Request, session service.Session) {
	var body struct {
		Amount, Date, Note, ClientKey string
		PersonID                      int64
		Opening, Interest             bool
	}
	id, err := pathID(r)
	if err == nil {
		err = readJSON(w, r, &body)
	}
	var from domain.AmountFrom
	if err == nil {
		from, err = parseAmountFrom(body.Amount, body.Date)
	}
	if err == nil {
		err = s.savings.AddContribution(r.Context(), session, domain.Contribution{
			InvestmentID: id, PersonID: body.PersonID, Amount: from.Amount, On: from.From,
			Note: strings.TrimSpace(body.Note), Opening: body.Opening, Interest: body.Interest, ClientKey: body.ClientKey,
		})
	}
	s.done(w, r, err)
}

func (s *Server) removeContribution(w http.ResponseWriter, r *http.Request, session service.Session) {
	id, err := pathID(r)
	if err == nil {
		err = s.savings.RemoveContribution(r.Context(), session, id)
	}
	s.done(w, r, err)
}

type growthJSON struct {
	Date  string `json:"date"`
	Value int64  `json:"value"`
	Added int64  `json:"added"`
	Gain  int64  `json:"gain"`
}

type contributionJSON struct {
	ID       int64  `json:"id"`
	Date     string `json:"date"`
	Amount   int64  `json:"amount"`
	PersonID int64  `json:"personId,omitempty"`
	Note     string `json:"note"`
	Opening  bool   `json:"opening"`
	Interest bool   `json:"interest"`
}

func (s *Server) investmentHistory(w http.ResponseWriter, r *http.Request, session service.Session) {
	id, err := pathID(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	growth, contributions, err := s.savings.History(r.Context(), session, id)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := struct {
		Growth        []growthJSON       `json:"growth"`
		Contributions []contributionJSON `json:"contributions"`
	}{make([]growthJSON, len(growth)), make([]contributionJSON, len(contributions))}
	for i, g := range growth {
		out.Growth[i] = growthJSON{g.On.Format(time.DateOnly), int64(g.Value), int64(g.Added), int64(g.Gain)}
	}
	for i, c := range contributions {
		out.Contributions[i] = contributionJSON{c.ID, c.On.Format(time.DateOnly), int64(c.Amount), c.PersonID, c.Note, c.Opening, c.Interest}
	}
	writeJSON(w, http.StatusOK, out)
}
