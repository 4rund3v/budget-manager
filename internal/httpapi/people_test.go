package httpapi

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
)

type world struct {
	*client
	bank, card any
	key        int
}

func newWorld(t *testing.T) *world {
	t.Helper()
	c, _ := setup(t)
	c.login()
	w := &world{client: c}
	w.bank = c.send("POST", "/api/accounts", map[string]any{"name": "Bank", "type": "bank", "openedOn": "2026-12-01"}, 201)["id"]
	w.card = c.send("POST", "/api/accounts", map[string]any{"name": "Card", "type": "credit_card", "openedOn": "2026-12-01", "dueDay": 5}, 201)["id"]
	return w
}

func (w *world) entry(kind, amount, category, date string, extra map[string]any, want int) any {
	w.t.Helper()
	w.key++
	body := map[string]any{
		"kind": kind, "amount": amount, "accountId": w.bank, "date": date, "paymentMethod": "upi",
		"clientKey": fmt.Sprintf("00000000-0000-0000-0000-%012d", w.key),
	}
	if category != "" {
		body["categoryId"] = w.category(category)
	}
	for k, v := range extra {
		body[k] = v
	}
	return w.send("POST", "/api/entries", body, want)["id"]
}

func (w *world) items(path string) []any {
	w.t.Helper()
	return w.send("GET", path, nil, 200)["items"].([]any)
}

func TestLoans(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ravi := w.send("POST", "/api/people", map[string]any{"name": "Ravi", "openingBalance": 1000}, 201)["id"]
	mina := w.send("POST", "/api/people", map[string]any{"name": "Mina"}, 201)["id"]
	with := func(person any) map[string]any { return map[string]any{"personId": person} }
	w.entry("expense", "5000", "Lent", "2026-12-02", with(ravi), 201)
	w.entry("income", "1500", "Loan returned to me", "2026-12-20", with(ravi), 201)
	w.entry("income", "800", "Borrowed", "2026-12-03", with(mina), 201)
	w.entry("expense", "300", "Loan I repaid", "2026-12-21", with(mina), 201)
	w.entry("expense", "10", "Lent", "2026-12-02", nil, 400)
	w.entry("expense", "10", "Groceries", "2026-12-02", with(ravi), 400)
	w.entry("expense", "10", "Lent", "2026-12-02", with(999), 400)

	balances := map[string]float64{}
	for _, p := range w.items("/api/people") {
		balances[p.(map[string]any)["name"].(string)] = p.(map[string]any)["balance"].(float64)
	}
	if balances["Ravi"] != 4500 || balances["Mina"] != -500 {
		t.Errorf("balances = %v; want Ravi 4500, Mina -500", balances)
	}
	if got := len(w.items(fmt.Sprintf("/api/entries?person=%v", ravi))); got != 2 {
		t.Errorf("Ravi has %d entries", got)
	}
	// Writing off the rest changes what is owed and nothing else.
	w.send("PUT", fmt.Sprintf("/api/people/%v", ravi), map[string]any{"name": "Ravi K", "openingBalance": -3500}, 204)
	if got := w.items("/api/people")[1].(map[string]any); got["name"] != "Ravi K" || got["balance"] != 0.0 {
		t.Errorf("after write-off = %v", got)
	}
	w.send("PUT", "/api/people/999", map[string]any{"name": "Nobody"}, 404)
	w.send("POST", "/api/recurring", map[string]any{
		"name": "Lend", "kind": "expense", "amount": "1", "accountId": w.bank, "categoryId": w.category("Lent"),
		"everyMonths": 1, "startsOn": "2027-01-01", "autoPost": true,
	}, 400)
}

func TestEventsAndExport(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	trip := w.send("POST", "/api/events", map[string]any{"name": "Goa", "startsOn": "2026-12-30", "endsOn": "2027-01-03"}, 201)["id"]
	w.send("POST", "/api/events", map[string]any{"name": "Bad", "startsOn": "2027-01-03", "endsOn": "2027-01-01"}, 400)
	on := map[string]any{"eventId": trip}
	w.entry("expense", "9000", "Travel", "2026-12-30", on, 201)
	w.entry("expense", "1200", "Food outside", "2027-01-02", map[string]any{"eventId": trip, "note": "=HYPERLINK(\"x\")"}, 201)
	w.entry("cashback", "200", "Travel", "2027-01-02", on, 201)
	w.entry("income", "3000", "Other income", "2027-01-03", on, 201)
	w.entry("expense", "77", "Groceries", "2027-01-02", nil, 201)

	event := w.items("/api/events")[0].(map[string]any)
	if event["expense"] != 10000.0 || event["income"] != 3000.0 {
		t.Errorf("event = %v", event)
	}
	spending := fmt.Sprint(w.items(fmt.Sprintf("/api/events/%v/spending", trip)))
	if !strings.Contains(spending, "amount:8800") || !strings.Contains(spending, "amount:1200") {
		t.Errorf("spending = %s", spending)
	}
	if got := len(w.items(fmt.Sprintf("/api/entries?event=%v", trip))); got != 4 {
		t.Errorf("event has %d entries", got)
	}
	w.send("GET", "/api/entries", nil, 400)

	export := func(query string) string {
		r := httptest.NewRequest("GET", "/api/export?"+query, nil)
		r.AddCookie(w.cookie)
		rec := httptest.NewRecorder()
		w.handler.ServeHTTP(rec, r)
		if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/csv") {
			t.Fatalf("export = %d %s", rec.Code, rec.Body)
		}
		return rec.Body.String()
	}
	year := export("from=2026-01&to=2026-12")
	if want := "2026-12-30,2026-12,expense,9000,Travel,,Bank,,,Goa,,upi,"; !strings.Contains(year, want) || strings.Count(year, "\n") != 2 {
		t.Errorf("2026 export:\n%s", year)
	}
	if january := export("month=2027-01"); !strings.Contains(january, `"'=HYPERLINK(""x"")"`) {
		t.Errorf("formula was not made safe:\n%s", january)
	}
}

func TestCardReminders(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	path := fmt.Sprintf("/api/accounts/%v", w.card)
	w.send("PUT", path, map[string]any{"name": "Gold card", "statementDay": 15, "dueDay": 5}, 204)
	w.send("PUT", path, map[string]any{"name": "Gold card"}, 400)
	w.send("PUT", "/api/accounts/999", map[string]any{"name": "Nothing"}, 404)
	onCard := map[string]any{"accountId": w.card}
	w.entry("expense", "900", "Groceries", "2026-12-10", onCard, 201)
	w.entry("expense", "70", "Groceries", "2026-12-20", onCard, 201)

	if got := w.items("/api/reminders"); len(got) != 0 { // 24 December
		t.Errorf("too early: %v", got)
	}
	w.clock.set("2026-12-30")
	if got := fmt.Sprint(w.items("/api/reminders")); !strings.Contains(got, "amount:900") || !strings.Contains(got, "dueOn:2027-01-05") || !strings.Contains(got, "name:Gold card") {
		t.Errorf("reminder = %s", got)
	}
	w.clock.set("2027-01-08")
	if got := fmt.Sprint(w.items("/api/reminders")); !strings.Contains(got, "overdue:true") {
		t.Errorf("overdue = %s", got)
	}
	w.entry("transfer", "900", "", "2027-01-08", map[string]any{"toAccountId": w.card}, 201)
	if got := w.items("/api/reminders"); len(got) != 0 {
		t.Errorf("after paying: %v", got)
	}
}
