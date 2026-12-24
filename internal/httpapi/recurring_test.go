package httpapi

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestRecurringEndToEnd(t *testing.T) {
	t.Parallel()
	c, _ := setup(t)
	c.login()
	bank := c.send("POST", "/api/accounts", map[string]any{"name": "Bank", "type": "bank", "openedOn": "2026-12-01"}, 201)["id"]
	rule := func(name, category, kind, start string, auto bool) string {
		id := c.send("POST", "/api/recurring", map[string]any{
			"name": name, "kind": kind, "amount": "1000", "accountId": bank, "categoryId": c.category(category),
			"everyMonths": 1, "startsOn": start, "autoPost": auto,
		}, 201)["id"]
		return fmt.Sprintf("/api/recurring/%v", id)
	}
	totals := func(month string) string {
		return fmt.Sprint(c.send("GET", "/api/report?month="+month, nil, 200)["totals"])
	}
	wantTotals := func(month string, income, expense int) {
		t.Helper()
		want := fmt.Sprintf("map[expense:%d income:%d month:%s net:%d saved:0]", expense, income, month, income-expense)
		if got := totals(month); got != want {
			t.Errorf("got %s; want %s", got, want)
		}
	}

	// The test clock starts at 24 December 2026.
	salary := rule("Salary", "Salary", "income", "2026-12-29", true)
	power := rule("Power", "Electricity", "expense", "2026-12-20", false)
	c.send("POST", salary+"/amounts", map[string]any{"from": "2027-01-15", "amount": "1500"}, 204)
	c.send("POST", salary+"/amounts", map[string]any{"from": "2026-01-01", "amount": "1"}, 400)

	// Several runs at once must still post each item once.
	c.clock.set("2027-01-30")
	var group sync.WaitGroup
	for range 4 {
		group.Go(func() {
			if err := c.recurring.ProcessDue(context.Background()); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	wantTotals("2027-01", 1000, 0) // 29 December salary
	wantTotals("2027-02", 1500, 0) // 29 January salary, after the raise

	pending := c.send("GET", "/api/recurring/pending", nil, 200)["items"].([]any)
	if len(pending) != 2 {
		t.Fatalf("pending = %v", pending)
	}
	c.send("POST", power+"/occurrences/2026-12-20/confirm", map[string]any{"amount": "870.20"}, 204)
	c.send("POST", power+"/occurrences/2026-12-20/confirm", map[string]any{"amount": "870.20"}, 404)
	c.send("POST", power+"/occurrences/2027-01-20/skip", nil, 204)
	wantTotals("2026-12", 0, 871)

	// A deleted entry must not come back.
	entry := c.send("GET", "/api/entries?month=2027-02", nil, 200)["items"].([]any)[0].(map[string]any)
	c.send("DELETE", fmt.Sprintf("/api/entries/%v", entry["id"]), nil, 204)
	c.send("POST", salary+"/end", map[string]any{"endsOn": "2027-01-31"}, 204)
	c.clock.set("2027-06-01")
	if err := c.recurring.ProcessDue(context.Background()); err != nil {
		t.Fatal(err)
	}
	wantTotals("2027-02", 0, 0)
	wantTotals("2027-03", 0, 0)
	c.send("POST", "/api/recurring/999/end", map[string]any{"endsOn": "2027-01-31"}, 404)
}

// "Today" follows India, so an item due on the 30th posts just after midnight there.
func TestDueDateUsesLocalTime(t *testing.T) {
	t.Parallel()
	c, _ := setup(t)
	c.login()
	bank := c.send("POST", "/api/accounts", map[string]any{"name": "Bank", "type": "bank", "openedOn": "2026-12-01"}, 201)["id"]
	c.clock.setTime(time.Date(2026, 12, 29, 19, 0, 0, 0, time.UTC)) // 00:30 on the 30th in India
	c.send("POST", "/api/recurring", map[string]any{
		"name": "Rent", "kind": "expense", "amount": "40000", "accountId": bank, "categoryId": c.category("Rent"),
		"everyMonths": 1, "startsOn": "2026-12-30", "autoPost": true,
	}, 201)
	if got := len(c.send("GET", "/api/entries?month=2026-12", nil, 200)["items"].([]any)); got != 1 {
		t.Errorf("got %d entries", got)
	}
}

// A yearly bill entered as monthly by mistake.
func TestChangeRecurringItem(t *testing.T) {
	t.Parallel()
	w := newWorld(t) // 24 December 2026
	rule := func(months int, startsOn, amount string) map[string]any {
		return map[string]any{
			"name": "Car insurance", "kind": "expense", "amount": amount, "accountId": w.bank, "categoryId": w.category("Rent"),
			"everyMonths": months, "startsOn": startsOn, "autoPost": true,
		}
	}
	entries := func() int { return len(w.items(fmt.Sprintf("/api/entries?category=%v", w.category("Rent")))) }
	id := w.send("POST", "/api/recurring", rule(1, "2026-11-10", "12000"), 201)["id"]
	path := fmt.Sprintf("/api/recurring/%v", id)
	if got := entries(); got != 2 { // November and December
		t.Fatalf("got %d entries; want 2", got)
	}

	w.send("PUT", path, rule(12, "2027-11-10", "13000"), 204)
	w.clock.set("2027-11-09")
	run := func() {
		t.Helper()
		if err := w.recurring.ProcessDue(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	run()
	if got := entries(); got != 2 {
		t.Errorf("got %d entries before the yearly date; want 2", got)
	}
	w.clock.set("2027-12-31")
	run()
	latest := w.items("/api/entries?month=2027-11")
	if len(latest) != 1 || latest[0].(map[string]any)["amount"] != 13000.0 || entries() != 3 {
		t.Errorf("November 2027 = %v", latest)
	}

	// Going back to monthly must not fill in the months in between.
	w.send("PUT", path, rule(1, "2028-01-10", "1100"), 204)
	run()
	if got := entries(); got != 3 {
		t.Errorf("got %d entries after going back to monthly; want 3", got)
	}

	w.send("PUT", path, rule(13, "2028-01-10", "1100"), 400)
	wrongCategory := rule(1, "2028-01-10", "1100")
	wrongCategory["categoryId"] = w.category("Salary")
	w.send("PUT", path, wrongCategory, 400)
	w.newUser("ravi").send("PUT", path, rule(1, "2028-01-10", "1100"), 404)
}
