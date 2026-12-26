package httpapi

import (
	"context"
	"fmt"
	"testing"
)

func TestSpendingInsightsAndYearReport(t *testing.T) {
	t.Parallel()
	w := newWorld(t) // 24 December 2026
	w.entry("expense", "1000", "Groceries", "2026-10-05", nil, 201)
	w.entry("expense", "3000", "Groceries", "2026-11-05", nil, 201)
	w.entry("expense", "4500", "Groceries", "2026-12-05", nil, 201)
	w.entry("expense", "200", "Travel", "2026-11-06", nil, 201)
	w.entry("income", "90000", "Salary", "2026-12-01", nil, 201)
	w.send("POST", "/api/recurring", map[string]any{
		"name": "Rent", "kind": "expense", "amount": "40000", "accountId": w.bank, "categoryId": w.category("Rent"),
		"everyMonths": 1, "startsOn": "2026-12-10", "autoPost": true,
	}, 201)

	got := w.send("GET", "/api/insights/spending?month=2026-12", nil, 200)
	if got["unfinished"] != true {
		t.Error("December is not over")
	}
	lines := ""
	for _, c := range got["categories"].([]any) {
		c := c.(map[string]any)
		lines += fmt.Sprintf("%v %v/%v/%v;", c["name"], c["amount"], c["previous"], c["average"])
	}
	// September has nothing recorded, so averages are over October and November.
	if want := "Rent 40000/0/0;Groceries 4500/3000/2000;Travel 0/200/100;"; lines != want {
		t.Errorf("categories = %s; want %s", lines, want)
	}
	months := got["months"].([]any)
	if last := months[len(months)-1].(map[string]any); len(months) != 12 || last["fixed"] != 40000.0 || last["variable"] != 4500.0 {
		t.Errorf("December = %v", last)
	}

	year := w.send("GET", "/api/report/year?year=2026", nil, 200)
	top := year["categories"].([]any)[1].(map[string]any)
	if year["expense"] != 48700.0 || year["income"] != 90000.0 || len(year["months"].([]any)) != 12 || top["name"] != "Groceries" || top["amount"] != 8500.0 {
		t.Errorf("year = %v", year)
	}
	w.send("GET", "/api/report/year?year=x", nil, 400)
	w.send("GET", "/api/insights/spending", nil, 400)
	if got := w.newUser("ravi").send("GET", "/api/report/year?year=2026", nil, 200); got["expense"] != 0.0 {
		t.Errorf("another ledger = %v", got["expense"])
	}
}

func TestGoalInsights(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	goal := map[string]any{"name": "Freedom", "frequency": "monthly", "targetAmount": 1000000, "targetDate": "2028-02-01"}
	id := w.send("POST", "/api/goals", goal, 201)["id"]
	fund := w.send("POST", "/api/investments", map[string]any{"name": "Fund", "goalId": id, "openedOn": "2026-12-01", "openingInvested": 100000, "openingValue": 100000, "expectedReturn": 10.5}, 201)["id"]
	w.send("POST", fmt.Sprintf("/api/goals/%v/targets", id), map[string]any{"startsOn": "2027-01-01", "amount": "20000"}, 204)
	w.entry("saving", "15000", "", "2026-12-29", map[string]any{"investmentId": fund}, 201)
	w.clock.set("2027-02-10")
	if err := w.recurring.ProcessDue(context.Background()); err != nil {
		t.Fatal(err)
	}
	w.login()
	got := w.items("/api/insights/goals")[0].(map[string]any)
	if got["behind"] != 5000.0 || got["pace"] != 15000.0 || got["paceIsPlan"] != false || got["value"] != 115000.0 {
		t.Errorf("outlook = %v", got)
	}
	if got["short"].(float64) <= 0 || got["needed"].(float64) <= 60000 || len(got["path"].([]any)) != 13 || len(got["plan"].([]any)) != 15 {
		t.Errorf("projection = %v", got)
	}
	if m := got["makeUp"].(map[string]any); m["now"] != 5042.0 || m["months"] != 6.0 || m["cost"].(float64) <= 5500 {
		t.Errorf("make up = %v", m)
	}
	if part := got["parts"].([]any)[0].(map[string]any); part["expectedReturn"] != 10.5 || part["monthly"] != 15000.0 || part["growth"].(float64) <= 12000 {
		t.Errorf("part = %v", part)
	}
}

func TestInterestCompoundsWithoutCountingAsSaving(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	goal := w.send("POST", "/api/goals", map[string]any{"name": "Retirement", "frequency": "yearly"}, 201)["id"]
	ppf := map[string]any{"name": "PPF", "goalId": goal, "openedOn": "2026-12-24", "openingInvested": 1600000, "openingValue": 1600000, "expectedReturn": 7.1, "paysInterest": true}
	id := w.send("POST", "/api/investments", ppf, 201)["id"]
	path := fmt.Sprintf("/api/investments/%v", id)
	add := func(amount, date, key string, extra map[string]any, want int) {
		t.Helper()
		body := map[string]any{"amount": amount, "date": date, "clientKey": "00000000-0000-4000-8000-00000000000" + key, "interest": true}
		for k, v := range extra {
			body[k] = v
		}
		w.send("POST", path+"/contributions", body, want)
	}
	w.clock.set("2027-04-02")
	w.login()
	add("113600", "2027-04-01", "1", nil, 204)
	add("113600", "2027-04-01", "1", nil, 204) // sent twice, counted once
	add("1", "2027-05-01", "2", nil, 400)      // not paid yet
	add("1", "2026-12-01", "3", nil, 400)      // before tracking began
	add("1", "2027-04-01", "4", map[string]any{"opening": true}, 400)

	got := w.send("GET", "/api/savings", nil, 200)
	i, g := got["investments"].([]any)[0].(map[string]any), got["goals"].([]any)[0].(map[string]any)
	if i["value"] != 1713600.0 || i["invested"] != 1600000.0 || i["expectedReturn"] != 7.1 || i["paysInterest"] != true || g["saved"] != 0.0 {
		t.Errorf("investment = %v, goal = %v", i, g)
	}
	if report := w.send("GET", "/api/report?month=2027-04", nil, 200)["totals"].(map[string]any); report["income"] != 0.0 || report["saved"] != 0.0 {
		t.Errorf("interest changed the month: %v", report)
	}
	growth := w.send("GET", path+"/history", nil, 200)["growth"].([]any)
	if last := growth[len(growth)-1].(map[string]any); last["gain"] != 113600.0 || last["value"] != 1713600.0 {
		t.Errorf("growth = %v", growth)
	}
	ppf["expectedReturn"] = 31
	w.send("PUT", path, ppf, 400)
}

func TestCategoriesInsideOthers(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	food, outside, rent := w.category("Food"), w.category("Food outside"), w.category("Rent")
	bakery := w.send("POST", "/api/categories", map[string]any{"name": "Bakery", "kind": "expense", "parentId": food}, 201)["id"]
	w.entry("expense", "400", "Food outside", "2026-12-05", nil, 201)
	w.entry("expense", "100", "Bakery", "2026-12-06", nil, 201)
	w.entry("expense", "50", "Food", "2026-12-07", nil, 201)
	w.entry("expense", "500", "Rent", "2026-12-07", nil, 201)

	top := w.send("GET", "/api/report?month=2026-12", nil, 200)["categories"].([]any)
	if first := top[0].(map[string]any); len(top) != 2 || first["name"] != "Food" || first["amount"] != 550.0 || len(first["within"].([]any)) != 3 {
		t.Errorf("categories = %v", top)
	}
	if year := w.send("GET", "/api/report/year?year=2026", nil, 200); len(year["categories"].([]any)) != 2 || year["expense"] != 1050.0 {
		t.Errorf("year = %v", year)
	}
	if n := len(w.items(fmt.Sprintf("/api/entries?category=%v", food))); n != 3 {
		t.Errorf("Food has %d entries; want 3, with its parts", n)
	}
	if n := len(w.items(fmt.Sprintf("/api/entries?category=%v", bakery))); n != 1 {
		t.Errorf("Bakery has %d entries; want 1", n)
	}
	change := func(id any, name string, parent any, want int) {
		t.Helper()
		w.send("PUT", fmt.Sprintf("/api/categories/%v", id), map[string]any{"name": name, "parentId": parent}, want)
	}
	change(food, "Food", rent, 400)                 // it has parts of its own
	change(rent, "Rent", outside, 400)              // that one is already a part
	change(rent, "Rent", rent, 400)                 // itself
	change(rent, "Rent", w.category("Salary"), 400) // income
	change(rent, "Rent", 999999, 400)
	change(999999, "Rent", food, 404)
	change(rent, " ", 0, 400)
	change(rent, "Water", 0, 409) // taken
	change(w.category("Lent"), "Given", 0, 400)
	change(w.category("Loan repayment"), "EMI", 0, 400)
	change(w.category("Loan repayment"), "Loan repayment", rent, 204) // moving it is fine
	change(bakery, "Cakes", 0, 204)
	if w.category("Cakes") != bakery {
		t.Error("Bakery was not renamed")
	}
	if top := w.send("GET", "/api/report?month=2026-12", nil, 200)["categories"].([]any); len(top) != 3 {
		t.Errorf("after moving Bakery out = %v", top)
	}
	w.newUser("ravi").send("PUT", fmt.Sprintf("/api/categories/%v", bakery), map[string]any{"name": "Mine", "parentId": 0}, 404)
}

func TestDeleteCategory(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	food, travel, water, rent := w.category("Food"), w.category("Travel"), w.category("Water"), w.category("Rent")
	w.entry("expense", "400", "Travel", "2026-12-05", nil, 201)
	w.entry("expense", "100", "Food", "2026-12-05", nil, 201)
	w.send("POST", "/api/recurring", map[string]any{
		"name": "Rent", "kind": "expense", "amount": "9000", "accountId": w.bank, "categoryId": rent, "everyMonths": 1, "startsOn": "2027-01-10",
	}, 201)
	remove := func(id, moveTo any, want int) {
		t.Helper()
		path := fmt.Sprintf("/api/categories/%v", id)
		if moveTo != nil {
			path += fmt.Sprintf("?moveTo=%v", moveTo)
		}
		w.send("DELETE", path, nil, want)
	}
	remove(water, nil, 204)
	remove(water, nil, 404)
	remove(travel, nil, 400)                  // has an entry
	remove(rent, nil, 400)                    // has a recurring item
	remove(food, nil, 400)                    // has a part
	remove(travel, travel, 400)               // itself
	remove(travel, w.category("Lent"), 400)   // would need a person
	remove(travel, w.category("Salary"), 400) // income
	remove(travel, 999999, 400)
	remove(travel, "x", 400)
	remove(w.category("Salary"), nil, 400)
	remove(w.category("Untracked"), nil, 400)
	w.newUser("ravi").send("DELETE", fmt.Sprintf("/api/categories/%v?moveTo=%v", travel, food), nil, 404)

	remove(travel, food, 204)
	remove(rent, food, 204)
	report := w.send("GET", "/api/report?month=2026-12", nil, 200)
	if top := report["categories"].([]any); len(top) != 1 || top[0].(map[string]any)["amount"] != 500.0 {
		t.Errorf("categories = %v", top)
	}
	if n := len(w.items(fmt.Sprintf("/api/entries?category=%v", food))); n != 2 {
		t.Errorf("Food has %d entries; want 2", n)
	}
	if rule := w.items("/api/recurring")[0].(map[string]any); fmt.Sprint(rule["categoryId"]) != fmt.Sprint(food) {
		t.Errorf("rule = %v", rule)
	}
}
