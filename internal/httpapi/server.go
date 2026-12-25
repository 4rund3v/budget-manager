// Package httpapi exposes the use cases as a JSON API.
package httpapi

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"

	"budget-manager/internal/domain"
	"budget-manager/internal/service"

	"github.com/prometheus/client_golang/prometheus"
)

const (
	cookieName   = "__Host-session"
	maxBodyBytes = 64 << 10
)

// Server handles API requests.
type Server struct {
	auth      *service.Auth
	ledger    *service.Ledger
	recurring *service.Recurring
	savings   *service.Savings
	loans     *service.Loans
	log       *slog.Logger
	metrics   metrics
}

// New returns the handler for the API and web app, and registers its metrics. A nil web
// leaves the app out, as in tests.
func New(auth *service.Auth, ledger *service.Ledger, recurring *service.Recurring, savings *service.Savings, loans *service.Loans, log *slog.Logger, registry prometheus.Registerer, web fs.FS) http.Handler {
	s := &Server{auth: auth, ledger: ledger, recurring: recurring, savings: savings, loans: loans, log: log, metrics: newMetrics(registry)}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/login", s.login)
	mux.HandleFunc("POST /api/logout", s.logout)
	mux.HandleFunc("GET /api/accounts", s.private(s.listAccounts))
	mux.HandleFunc("POST /api/accounts", s.private(s.addAccount))
	mux.HandleFunc("PUT /api/accounts/{id}", s.private(s.changeAccount))
	mux.HandleFunc("GET /api/people", s.private(s.listPeople))
	mux.HandleFunc("POST /api/people", s.private(s.addPerson))
	mux.HandleFunc("PUT /api/people/{id}", s.private(s.changePerson))
	mux.HandleFunc("GET /api/events", s.private(s.listEvents))
	mux.HandleFunc("POST /api/events", s.private(s.addEvent))
	mux.HandleFunc("PUT /api/events/{id}", s.private(s.changeEvent))
	mux.HandleFunc("GET /api/events/{id}/spending", s.private(s.eventSpending))
	mux.HandleFunc("GET /api/reminders", s.private(s.listReminders))
	mux.HandleFunc("GET /api/insights/goals", s.private(s.goalInsights))
	mux.HandleFunc("GET /api/insights/spending", s.private(s.spendingInsights))
	mux.HandleFunc("GET /api/report/year", s.private(s.yearReport))
	mux.HandleFunc("GET /api/savings", s.private(s.listSavings))
	mux.HandleFunc("POST /api/goals", s.private(s.addGoal))
	mux.HandleFunc("PUT /api/goals/{id}", s.private(s.changeGoal))
	mux.HandleFunc("POST /api/goals/{id}/targets", s.private(s.setTarget))
	mux.HandleFunc("POST /api/investments", s.private(s.addInvestment))
	mux.HandleFunc("PUT /api/investments/{id}", s.private(s.changeInvestment))
	mux.HandleFunc("POST /api/investments/{id}/values", s.private(s.setValuation))
	mux.HandleFunc("POST /api/investments/{id}/contributions", s.private(s.addContribution))
	mux.HandleFunc("GET /api/investments/{id}/history", s.private(s.investmentHistory))
	mux.HandleFunc("DELETE /api/contributions/{id}", s.private(s.removeContribution))
	mux.HandleFunc("GET /api/loans", s.private(s.listLoans))
	mux.HandleFunc("POST /api/loans", s.private(s.addLoan))
	mux.HandleFunc("PUT /api/loans/{id}", s.private(s.changeLoan))
	mux.HandleFunc("POST /api/loans/{id}/disbursements", s.private(s.disburseLoan))
	mux.HandleFunc("GET /api/worth", s.private(s.worth))
	mux.HandleFunc("GET /api/export", s.private(s.export))
	mux.HandleFunc("GET /api/categories", s.private(s.listCategories))
	mux.HandleFunc("POST /api/categories", s.private(s.addCategory))
	mux.HandleFunc("PUT /api/categories/{id}", s.private(s.changeCategory))
	mux.HandleFunc("DELETE /api/categories/{id}", s.private(s.removeCategory))
	mux.HandleFunc("GET /api/entries", s.private(s.listEntries))
	mux.HandleFunc("POST /api/entries", s.private(s.addEntry))
	mux.HandleFunc("PUT /api/entries/{id}", s.private(s.changeEntry))
	mux.HandleFunc("DELETE /api/entries/{id}", s.private(s.removeEntry))
	mux.HandleFunc("GET /api/recurring", s.private(s.listRecurring))
	mux.HandleFunc("POST /api/recurring", s.private(s.addRecurring))
	mux.HandleFunc("PUT /api/recurring/{id}", s.private(s.changeRecurring))
	mux.HandleFunc("GET /api/recurring/pending", s.private(s.listPending))
	mux.HandleFunc("POST /api/recurring/{id}/amounts", s.private(s.changeRecurringAmount))
	mux.HandleFunc("POST /api/recurring/{id}/end", s.private(s.endRecurring))
	mux.HandleFunc("POST /api/recurring/{id}/occurrences/{date}/confirm", s.private(s.confirmPending))
	mux.HandleFunc("POST /api/recurring/{id}/occurrences/{date}/skip", s.private(s.skipPending))
	mux.HandleFunc("GET /api/report", s.private(s.report))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})
	if web != nil {
		mux.Handle("/", staticFiles(web))
	}
	// CrossOriginProtection rejects state-changing requests sent by other sites.
	return s.observe(http.NewCrossOriginProtection().Handler(mux))
}

type privateHandler func(http.ResponseWriter, *http.Request, service.Session)

// private runs next only for a logged-in user.
func (s *Server) private(next privateHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(cookieName)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "please log in")
			return
		}
		session, err := s.auth.Authenticate(r.Context(), cookie.Value)
		if errors.Is(err, domain.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, "please log in")
			return
		}
		if err != nil {
			s.fail(w, r, err)
			return
		}
		next(w, r, session)
	}
}

// fail maps an error to a response. Unexpected errors are logged and hidden from the client.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	var invalid domain.ValidationError
	switch {
	case errors.As(err, &invalid):
		writeError(w, http.StatusBadRequest, invalid.Error())
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, "not found")
	case errors.Is(err, domain.ErrDuplicate):
		writeError(w, http.StatusConflict, domain.ErrDuplicate.Error())
	case errors.Is(err, service.ErrBadLogin):
		writeError(w, http.StatusUnauthorized, service.ErrBadLogin.Error())
	case errors.Is(err, service.ErrTooManyAttempts):
		writeError(w, http.StatusTooManyRequests, service.ErrTooManyAttempts.Error())
	default:
		s.log.ErrorContext(r.Context(), "request failed", "error", err)
		writeError(w, http.StatusInternalServerError, "something went wrong")
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	// A failed write means the client has gone, so there is nobody to tell.
	_ = json.NewEncoder(w).Encode(body)
}

func readJSON(w http.ResponseWriter, r *http.Request, into any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(into); err != nil {
		return domain.ValidationError("request is not valid JSON for this operation")
	}
	return nil
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, domain.ErrNotFound
	}
	return id, nil
}
