package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"budget-manager/internal/postgres"
	"budget-manager/internal/service"

	"github.com/jackc/pgx/v5"
	"github.com/prometheus/client_golang/prometheus"
	"golang.org/x/crypto/bcrypt"
)

// testClock is a clock that tests can move.
type testClock struct {
	mu   sync.Mutex
	time time.Time
}

func (c *testClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.time
}

func (c *testClock) setTime(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.time = t
}

func (c *testClock) set(date string) {
	t, err := time.Parse(time.DateOnly, date)
	if err != nil {
		panic(err)
	}
	c.setTime(t)
}

type client struct {
	clock     *testClock
	recurring *service.Recurring
	auth      *service.Auth
	t         *testing.T
	handler   http.Handler
	cookie    *http.Cookie
}

func (c *client) send(method, path string, body any, wantStatus int) map[string]any {
	c.t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		c.t.Fatal(err)
	}
	r := httptest.NewRequest(method, path, bytes.NewReader(data))
	if c.cookie != nil {
		r.AddCookie(c.cookie)
	}
	w := httptest.NewRecorder()
	c.handler.ServeHTTP(w, r)
	if w.Code != wantStatus {
		c.t.Fatalf("%s %s = %d %s; want %d", method, path, w.Code, w.Body, wantStatus)
	}
	for _, cookie := range w.Result().Cookies() {
		c.cookie = cookie
	}
	var out any
	if w.Body.Len() > 0 {
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			c.t.Fatal(err)
		}
	}
	if list, ok := out.([]any); ok {
		return map[string]any{"items": list}
	}
	object, _ := out.(map[string]any)
	return object
}

func setup(t *testing.T) (*client, *bytes.Buffer) {
	t.Helper()
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		t.Skip("TEST_DATABASE_URL is not set; run `make test`")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, base)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("api_%d_%s", os.Getpid(), strings.ToLower(t.Name()))
	_, err = admin.Exec(ctx, "CREATE DATABASE "+name)
	if err := errors.Join(err, admin.Close(ctx)); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	store, err := postgres.Open(ctx, u.String(), 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	auth, err := service.NewAuth(store, bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if err := auth.Register(ctx, "asha", "Asha", "correct horse"); err != nil {
		t.Fatal(err)
	}
	logs := &bytes.Buffer{}
	log := slog.New(LogHandler{slog.NewJSONHandler(logs, nil)})
	zone, err := time.LoadLocation("Asia/Kolkata")
	if err != nil {
		t.Fatal(err)
	}
	clock := &testClock{}
	clock.set("2026-12-24")
	today := service.ClockIn(zone, clock.now)
	ledger := service.NewLedger(store, today)
	recurring := service.NewRecurring(store, ledger, today)
	handler := New(auth, ledger, recurring, service.NewSavings(store, today), service.NewLoans(store, today), log, prometheus.NewRegistry(), nil)
	return &client{t: t, handler: handler, clock: clock, recurring: recurring, auth: auth}, logs
}

// newUser returns a logged-in client for another user of the same server.
func (c *client) newUser(name string) *client {
	c.t.Helper()
	if err := c.auth.Register(context.Background(), name, name, "correct horse"); err != nil {
		c.t.Fatal(err)
	}
	other := &client{t: c.t, handler: c.handler}
	other.send("POST", "/api/login", map[string]string{"username": name, "password": "correct horse"}, 204)
	return other
}

func (c *client) login() {
	c.t.Helper()
	c.send("POST", "/api/login", map[string]string{"username": "asha", "password": "correct horse"}, 204)
}

func (c *client) category(name string) float64 {
	c.t.Helper()
	for _, item := range c.send("GET", "/api/categories", nil, 200)["items"].([]any) {
		if category := item.(map[string]any); category["name"] == name {
			return category["id"].(float64)
		}
	}
	c.t.Fatalf("no category %q", name)
	return 0
}

func TestMonthEndToEnd(t *testing.T) {
	t.Parallel()
	c, logs := setup(t)
	c.login()
	bank := c.send("POST", "/api/accounts", map[string]any{"name": "Bank", "type": "bank", "openedOn": "2026-12-01"}, 201)["id"]
	card := c.send("POST", "/api/accounts", map[string]any{"name": "Card", "type": "credit_card", "openedOn": "2026-12-01", "dueDay": 5}, 201)["id"]
	key := 0
	entry := func(fields map[string]any) map[string]any {
		key++
		fields["clientKey"] = fmt.Sprintf("00000000-0000-0000-0000-%012d", key)
		fields["paymentMethod"] = "upi"
		return fields
	}
	// Salary on the 29th pays for January, while the purchase and bill stay in December.
	c.send("POST", "/api/entries", entry(map[string]any{"kind": "income", "amount": "80000", "accountId": bank, "categoryId": c.category("Salary"), "date": "2026-12-29"}), 201)
	food := entry(map[string]any{"kind": "expense", "amount": "499.10", "accountId": card, "categoryId": c.category("Food outside"), "date": "2026-12-29", "note": "secret dinner"})
	id := c.send("POST", "/api/entries", food, 201)["id"]
	c.send("POST", "/api/entries", entry(map[string]any{"kind": "transfer", "amount": "500", "accountId": bank, "toAccountId": card, "date": "2026-12-31"}), 201)

	december := c.send("GET", "/api/report?month=2026-12", nil, 200)
	if got := fmt.Sprint(december["totals"]); got != "map[expense:500 income:0 month:2026-12 net:-500 saved:0]" {
		t.Errorf("December = %s", got)
	}
	if got := len(december["trend"].([]any)); got != 12 {
		t.Errorf("trend has %d months", got)
	}
	january := c.send("GET", "/api/report?month=2027-01", nil, 200)
	if got := fmt.Sprint(january["totals"]); got != "map[expense:0 income:80000 month:2027-01 net:80000 saved:0]" {
		t.Errorf("January = %s", got)
	}
	for _, item := range c.send("GET", "/api/accounts", nil, 200)["items"].([]any) {
		account := item.(map[string]any)
		if want := map[any]float64{"Bank": 79500, "Card": 0}[account["name"]]; account["balance"] != want {
			t.Errorf("%v balance = %v; want %v", account["name"], account["balance"], want)
		}
	}

	path := fmt.Sprintf("/api/entries/%v", id)
	food["amount"] = "600"
	c.send("PUT", path, food, 204)
	c.send("DELETE", path, nil, 204)
	c.send("DELETE", path, nil, 404)

	for _, private := range []string{"secret dinner", "80000", "correct horse", "month="} {
		if strings.Contains(logs.String(), private) {
			t.Errorf("logs contain %q", private)
		}
	}
	if !strings.Contains(logs.String(), `"request_id"`) {
		t.Error("logs have no request ID")
	}
}

func TestAccessControl(t *testing.T) {
	t.Parallel()
	c, _ := setup(t)
	c.send("GET", "/api/accounts", nil, 401)
	c.login()
	c.send("GET", "/api/accounts", nil, 200)

	r := httptest.NewRequest("POST", "/api/logout", nil)
	r.AddCookie(c.cookie)
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	w := httptest.NewRecorder()
	c.handler.ServeHTTP(w, r)
	if w.Code != http.StatusForbidden {
		t.Errorf("request from another site = %d", w.Code)
	}

	old := *c.cookie
	c.send("POST", "/api/logout", nil, 204)
	c.cookie = &old
	c.send("GET", "/api/accounts", nil, 401)
}

func TestRepeatedBadLoginsAreBlocked(t *testing.T) {
	t.Parallel()
	c, _ := setup(t)
	for range 5 {
		c.send("POST", "/api/login", map[string]string{"username": "asha", "password": "wrong"}, 401)
	}
	c.send("POST", "/api/login", map[string]string{"username": "asha", "password": "correct horse"}, 429)
}

func TestBadInputIsRejected(t *testing.T) {
	t.Parallel()
	c, _ := setup(t)
	c.login()
	c.send("GET", "/api/report?month=soon", nil, 400)
	c.send("POST", "/api/accounts", map[string]any{"name": "Card", "type": "credit_card", "openedOn": "2026-12-01"}, 400)
	c.send("POST", "/api/categories", map[string]any{"name": "Rent", "kind": "expense"}, 409)
	c.send("POST", "/api/categories", map[string]any{"name": "Rent", "surprise": true}, 400)
	c.send("POST", "/api/entries", map[string]any{
		"kind": "expense", "amount": "10", "accountId": 999, "categoryId": c.category("Rent"), "date": "2026-12-01",
		"paymentMethod": "upi", "clientKey": "00000000-0000-0000-0000-000000000001",
	}, 400)
}
