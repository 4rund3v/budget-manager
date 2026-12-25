package httpapi

import (
	"fmt"
	"testing"
)

func TestSavings(t *testing.T) {
	t.Parallel()
	w := newWorld(t) // 24 December 2026
	goal := func(name, frequency string) any {
		return w.send("POST", "/api/goals", map[string]any{"name": name, "frequency": frequency, "targetAmount": 5000000}, 201)["id"]
	}
	invest := func(name, platform string, goalID any, invested, value int) any {
		return w.send("POST", "/api/investments", map[string]any{
			"name": name, "platform": platform, "goalId": goalID, "openedOn": "2026-12-01", "openingInvested": invested, "openingValue": value,
		}, 201)["id"]
	}
	retirement, freedom := goal("Retirement", "yearly"), goal("Financial freedom", "monthly")
	epf := invest("EPF", "EPFO", retirement, 100000, 120000)
	ppf := invest("PPF", "SBI", retirement, 600000, 800000)
	groww := invest("Groww funds", "Groww", freedom, 0, 0)
	w.send("POST", "/api/investments", map[string]any{"name": "Lost", "goalId": 999, "openedOn": "2026-12-01"}, 400)

	wife := w.send("POST", "/api/people", map[string]any{"name": "Wife"}, 201)["id"]
	contribute := func(id any, amount string, person any, key int) {
		w.send("POST", fmt.Sprintf("/api/investments/%v/contributions", id), map[string]any{
			"amount": amount, "date": "2026-12-05", "personId": person, "clientKey": fmt.Sprintf("10000000-0000-0000-0000-%012d", key),
		}, 204)
	}
	contribute(epf, "1800", 0, 1)
	contribute(epf, "1800", 0, 1) // a retry
	contribute(ppf, "50000", wife, 2)
	w.entry("saving", "150000", "", "2026-12-10", map[string]any{"investmentId": ppf}, 201)
	w.entry("saving", "20000", "", "2026-12-10", map[string]any{"investmentId": groww}, 201)
	w.entry("withdrawal", "5000", "", "2026-12-12", map[string]any{"investmentId": groww}, 201)
	w.entry("saving", "1", "", "2026-12-10", nil, 400)

	target := func(id any, from, amount string, once bool, want int) {
		w.send("POST", fmt.Sprintf("/api/goals/%v/targets", id), map[string]any{"startsOn": from, "amount": amount, "once": once}, want)
	}
	target(retirement, "2026-12-24", "150000", false, 204)
	target(freedom, "2026-06-01", "20000", false, 204)
	target(freedom, "2026-12-15", "30000", true, 204)
	target(999, "2026-12-15", "1", true, 404)
	w.send("POST", fmt.Sprintf("/api/investments/%v/values", ppf), map[string]any{"date": "2026-12-20", "value": 1050000}, 204)
	w.send("POST", fmt.Sprintf("/api/investments/%v/values", ppf), map[string]any{"date": "2026-11-20", "value": 1}, 400)

	overview := w.send("GET", "/api/savings", nil, 200)
	goals := map[any]map[string]any{}
	for _, g := range overview["goals"].([]any) {
		goals[g.(map[string]any)["name"]] = g.(map[string]any)
	}
	for name, want := range map[string]string{
		"Retirement":        "invested 901800 value 1171800 saved 201800 of 150000 from 2026-04-01",
		"Financial freedom": "invested 15000 value 15000 saved 15000 of 30000 from 2026-12-01",
	} {
		g := goals[name]
		if got := fmt.Sprintf("invested %.0f value %.0f saved %.0f of %.0f from %v", g["invested"], g["value"], g["saved"], g["planned"], g["periodStart"]); got != want {
			t.Errorf("%s: got %s; want %s", name, got, want)
		}
	}
	history := w.send("GET", fmt.Sprintf("/api/investments/%v/history", ppf), nil, 200)
	if got := history["growth"].([]any)[1].(map[string]any); got["added"] != 200000.0 || got["gain"] != 50000.0 {
		t.Errorf("PPF growth = %v", got)
	}

	// Only money from the user's own accounts is in the report.
	totals := w.send("GET", "/api/report?month=2026-12", nil, 200)["totals"]
	if got := fmt.Sprint(totals); got != "map[expense:0 income:0 month:2026-12 net:-165000 saved:165000]" {
		t.Errorf("totals = %s", got)
	}
	for _, a := range w.items("/api/accounts") {
		if account := a.(map[string]any); account["name"] == "Bank" && account["balance"] != -165000.0 {
			t.Errorf("bank = %v", account["balance"])
		}
	}

	// An investment can move to another goal and takes its history along.
	w.send("PUT", fmt.Sprintf("/api/investments/%v", epf), map[string]any{
		"name": "EPF", "platform": "EPFO", "goalId": freedom, "openingInvested": 100000, "openingValue": 120000,
	}, 204)
	contributions := w.send("GET", fmt.Sprintf("/api/investments/%v/history", epf), nil, 200)["contributions"].([]any)
	w.send("DELETE", fmt.Sprintf("/api/contributions/%v", contributions[0].(map[string]any)["id"]), nil, 204)
	for _, g := range w.send("GET", "/api/savings", nil, 200)["goals"].([]any) {
		if g := g.(map[string]any); g["name"] == "Financial freedom" && g["value"] != 135000.0 {
			t.Errorf("after moving EPF = %v", g["value"])
		}
	}
}

func TestMonthlyInvestmentPostsItself(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	goal := w.send("POST", "/api/goals", map[string]any{"name": "Freedom"}, 201)["id"]
	fund := w.send("POST", "/api/investments", map[string]any{"name": "Fund", "goalId": goal, "openedOn": "2026-12-01"}, 201)["id"]
	w.send("POST", "/api/recurring", map[string]any{
		"name": "SIP", "kind": "saving", "amount": "10000", "accountId": w.bank, "investmentId": fund,
		"everyMonths": 1, "startsOn": "2026-12-05", "autoPost": true,
	}, 201)
	got := w.send("GET", "/api/savings", nil, 200)["investments"].([]any)[0].(map[string]any)
	if got["invested"] != 10000.0 {
		t.Errorf("fund = %v", got)
	}
	if n := len(w.items(fmt.Sprintf("/api/entries?investment=%v", fund))); n != 1 {
		t.Errorf("fund has %d entries", n)
	}
}

func TestSavingsStayInTheirLedger(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	goal := w.send("POST", "/api/goals", map[string]any{"name": "Mine"}, 201)["id"]
	fund := w.send("POST", "/api/investments", map[string]any{"name": "Fund", "goalId": goal, "openedOn": "2026-12-01"}, 201)["id"]
	other := w.newUser("ravi")
	other.send("PUT", fmt.Sprintf("/api/goals/%v", goal), map[string]any{"name": "Taken"}, 404)
	other.send("POST", fmt.Sprintf("/api/goals/%v/targets", goal), map[string]any{"startsOn": "2026-12-01", "amount": "1"}, 404)
	other.send("POST", fmt.Sprintf("/api/investments/%v/values", fund), map[string]any{"date": "2026-12-20", "value": 1}, 404)
	other.send("GET", fmt.Sprintf("/api/investments/%v/history", fund), nil, 404)
	other.send("POST", fmt.Sprintf("/api/investments/%v/contributions", fund), map[string]any{
		"amount": "1", "date": "2026-12-20", "clientKey": "20000000-0000-0000-0000-000000000001",
	}, 400)
}

// Some of the money already in an investment may be someone else's.
func TestOpeningShare(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	goal := w.send("POST", "/api/goals", map[string]any{"name": "Child", "frequency": "monthly"}, 201)["id"]
	fund := w.send("POST", "/api/investments", map[string]any{
		"name": "PPF", "goalId": goal, "openedOn": "2026-12-01", "openingInvested": 300000, "openingValue": 320000,
	}, 201)["id"]
	wife := w.send("POST", "/api/people", map[string]any{"name": "Wife"}, 201)["id"]
	add := func(key, amount string, opening bool, want int) {
		w.send("POST", fmt.Sprintf("/api/investments/%v/contributions", fund), map[string]any{
			"amount": amount, "date": "2026-12-01", "personId": wife, "opening": opening, "clientKey": "30000000-0000-0000-0000-00000000000" + key,
		}, want)
	}
	add("1", "200000", true, 204)
	add("1", "200000", true, 204) // a retry
	add("2", "100001", true, 400) // more than was put in
	add("3", "5000", false, 204)
	overview := w.send("GET", "/api/savings", nil, 200)
	got := overview["investments"].([]any)[0].(map[string]any)
	share := got["shares"].([]any)[0].(map[string]any)
	if got["invested"] != 305000.0 || got["value"] != 325000.0 || share["amount"] != 205000.0 || share["personId"] != wife {
		t.Errorf("investment = %v", got)
	}
	if saved := overview["goals"].([]any)[0].(map[string]any)["saved"]; saved != 5000.0 {
		t.Errorf("saved this month = %v; want 5000", saved)
	}
}

func TestSomeoneElsesGoalIsNotMyWorth(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	kid := w.send("POST", "/api/people", map[string]any{"name": "Kid"}, 201)["id"]
	mine := w.send("POST", "/api/goals", map[string]any{"name": "Retirement"}, 201)["id"]
	theirs := w.send("POST", "/api/goals", map[string]any{"name": "Child", "personId": kid}, 201)["id"]
	w.send("POST", "/api/goals", map[string]any{"name": "Nobody", "personId": 999}, 400)
	for goal, value := range map[any]int{mine: 9000, theirs: 1000} {
		w.send("POST", "/api/investments", map[string]any{
			"name": fmt.Sprint("Fund ", goal), "goalId": goal, "openedOn": "2026-12-01", "openingInvested": value, "openingValue": value,
		}, 201)
	}
	check := func(investments, others float64) {
		t.Helper()
		if got := w.send("GET", "/api/worth", nil, 200); got["investments"] != investments || got["others"] != others || got["total"] != investments {
			t.Errorf("worth = %v; want %v mine, %v theirs", got, investments, others)
		}
	}
	check(9000, 1000)
	path := fmt.Sprintf("/api/goals/%v", mine)
	w.send("PUT", path, map[string]any{"name": "Retirement", "personId": 999}, 400)
	w.send("PUT", path, map[string]any{"name": "Retirement", "personId": kid}, 204)
	check(0, 10000)
}

// Salary often arrives on the 29th and is invested at once, so both count for January.
func TestLateSavingCountsForNextMonth(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.clock.set("2026-12-29")
	fund := func(name, frequency string) any {
		goal := w.send("POST", "/api/goals", map[string]any{"name": name, "frequency": frequency}, 201)["id"]
		return w.send("POST", "/api/investments", map[string]any{"name": name, "goalId": goal, "openedOn": "2026-12-01"}, 201)["id"]
	}
	monthly, yearly := fund("Monthly", "monthly"), fund("Yearly", "yearly")
	w.entry("income", "100000", "Salary", "2026-12-29", nil, 201)
	w.entry("saving", "20000", "", "2026-12-29", map[string]any{"investmentId": monthly}, 201)
	w.entry("saving", "500", "", "2026-12-24", map[string]any{"investmentId": monthly}, 201)
	w.entry("saving", "300", "", "2026-12-29", map[string]any{"investmentId": monthly, "month": "2026-12"}, 201)
	w.send("POST", fmt.Sprintf("/api/investments/%v/contributions", monthly), map[string]any{
		"amount": "1000", "date": "2026-12-30", "clientKey": "40000000-0000-0000-0000-000000000001",
	}, 204)
	w.entry("saving", "700", "", "2027-03-30", map[string]any{"investmentId": yearly}, 201)

	saved := func(name string) any {
		for _, g := range w.send("GET", "/api/savings", nil, 200)["goals"].([]any) {
			if g := g.(map[string]any); g["name"] == name {
				return g["saved"]
			}
		}
		return nil
	}
	check := func(what string, got, want any) {
		t.Helper()
		if got != want {
			t.Errorf("%s = %v; want %v", what, got, want)
		}
	}
	report := func(month string) any {
		return w.send("GET", "/api/report?month="+month, nil, 200)["totals"].(map[string]any)["saved"]
	}
	check("December report", report("2026-12"), 800.0)
	check("January report", report("2027-01"), 20000.0)
	check("goal in December", saved("Monthly"), 800.0)
	// The PPF year ends on 31 March, whatever month the money counts for.
	check("yearly goal", saved("Yearly"), 700.0)
	w.clock.set("2027-01-05")
	w.login()
	check("goal in January", saved("Monthly"), 21000.0)
}
