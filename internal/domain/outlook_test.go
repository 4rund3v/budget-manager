package domain

import (
	"testing"
	"time"
)

func saving(t *testing.T, id int64, date string, amount Rupees) Flow {
	t.Helper()
	on := day(t, date)
	return Flow{InvestmentID: id, On: on, Amount: amount, Month: SalaryMonth(on)}
}

func TestOutlookAgainstPlan(t *testing.T) {
	target := day(t, "2028-04-01")
	goal := Goal{
		Frequency: Monthly, TargetAmount: 200000, TargetDate: &target,
		Targets: []Target{{day(t, "2027-01-01"), false, 10000}, {day(t, "2027-03-01"), true, 5000}},
	}
	fund := []Investment{{ID: 1, OpenedOn: day(t, "2026-12-24"), OpeningInvested: 50000, OpeningValue: 50000}}
	flows := []Flow{
		saving(t, 1, "2026-12-29", 10000), // January
		saving(t, 1, "2027-02-10", 7000),
		saving(t, 2, "2027-02-10", 99999), // another goal
		saving(t, 1, "2027-04-02", 1000),
	}
	o := goal.Outlook(fund, flows, nil, day(t, "2027-04-15"))

	if len(o.Periods) != 4 || o.Periods[2].Planned != 5000 || o.Periods[0].Saved != 10000 || !o.Periods[3].Open {
		t.Errorf("periods = %+v", o.Periods)
	}
	// February is 3,000 short and March 5,000. April is not over.
	if o.Behind != 8000 {
		t.Errorf("behind = %d; want 8000", o.Behind)
	}
	if o.Pace != 5666 || o.PaceIsPlan { // 17,000 over three months
		t.Errorf("pace = %d", o.Pace)
	}
	if o.Value != 68000 || len(o.History) != 5 || o.History[1].Amount != 60000 {
		t.Errorf("value = %d, history = %+v", o.Value, o.History)
	}
	// 132,000 is missing with 12 months left and no growth.
	if o.Needed != 11000 || o.Expected != 68000+12*5666 {
		t.Errorf("needed = %d, expected = %d", o.Needed, o.Expected)
	}
	if last := o.Path[len(o.Path)-1]; len(o.Path) != 13 || last.Needed != 200000 || last.Expected != o.Expected {
		t.Errorf("path = %+v", o.Path)
	}
}

func TestMakingUpForMissedSaving(t *testing.T) {
	target := day(t, "2028-04-15")
	goal := Goal{Frequency: Monthly, TargetAmount: 500000, TargetDate: &target, Targets: []Target{{day(t, "2027-01-01"), false, 10000}}}
	fund := []Investment{{ID: 1, OpenedOn: day(t, "2026-12-10"), OpeningInvested: 100000, OpeningValue: 100000, ExpectedReturn: 1000}}
	january, today := saving(t, 1, "2027-01-10", 10000), day(t, "2027-04-15")

	o := goal.Outlook(fund, []Flow{january}, nil, today)
	// February and March were missed: 10,000 for two months and 10,000 for one, at 10% a year.
	if o.Behind != 20000 || o.MakeUp.Now != 20240 || o.MakeUp.Months != 6 {
		t.Errorf("behind = %d, make up = %+v", o.Behind, o.MakeUp)
	}
	// Six payments cover it with their own growth. A year later it would have been 10% more.
	if o.MakeUp.Monthly < 3374 || o.MakeUp.Monthly > 3480 || o.MakeUp.Cost != 22264 {
		t.Errorf("make up = %+v", o.MakeUp)
	}
	// The plan starts at December's worth, and ends on the target date after 16 payments.
	first, last := o.Plan[0], o.Plan[len(o.Plan)-1]
	if len(o.Plan) != 17 || first.Amount != 100000 || !first.On.Equal(day(t, "2026-12-31")) || !last.On.Equal(target) {
		t.Errorf("plan of %d = %+v", len(o.Plan), o.Plan)
	}
	if o.Plan[1].Amount != 110797 || last.Amount <= 260000+13000 {
		t.Errorf("plan = %+v", o.Plan)
	}

	// Paying it now, with April's own 10,000, closes the gap.
	o = goal.Outlook(fund, []Flow{january, saving(t, 1, "2027-04-10", 20000)}, nil, today)
	if o.Behind != 20000 {
		t.Errorf("April is not over, so behind = %d", o.Behind)
	}
	o = goal.Outlook(fund, []Flow{january, saving(t, 1, "2027-04-10", 30000)}, nil, day(t, "2027-05-02"))
	if o.Behind != 0 || o.MakeUp != (MakeUp{}) {
		t.Errorf("behind = %d, make up = %+v", o.Behind, o.MakeUp)
	}
}

func TestOutlookBeforeThePlanBegins(t *testing.T) {
	target := day(t, "2028-01-01")
	goal := Goal{Frequency: Monthly, TargetAmount: 500000, TargetDate: &target, Targets: []Target{{day(t, "2027-01-01"), false, 10000}}}
	fund := []Investment{{ID: 1, OpenedOn: day(t, "2026-12-24"), OpeningValue: 100000}}
	o := goal.Outlook(fund, nil, nil, day(t, "2026-12-25"))
	if len(o.Periods) != 0 || o.Pace != 10000 || !o.PaceIsPlan || o.Expected != 230000 || o.Plan[len(o.Plan)-1].Amount != 230000 {
		t.Errorf("outlook = %+v", o)
	}
}

func TestPlanPathCountsEarlySavingOnce(t *testing.T) {
	target := day(t, "2027-12-31")
	goal := Goal{Frequency: Monthly, TargetAmount: 500000, TargetDate: &target, Targets: []Target{{day(t, "2026-12-01"), false, 10000}}}
	fund := []Investment{{ID: 1, OpenedOn: day(t, "2026-12-24"), OpeningValue: 100000}}

	// Saved for December before tracking began, so the opening value already has it.
	flows := []Flow{saving(t, 1, "2026-11-29", 10000)}
	if plan := goal.Outlook(fund, flows, nil, day(t, "2026-12-26")).Plan; plan[0].Amount != 100000 || plan[1].Amount != 110000 {
		t.Errorf("saved before tracking = %+v", plan[:2])
	}
	// Only part of it was saved, so the rest is still planned.
	flows[0].Amount = 4000
	if plan := goal.Outlook(fund, flows, nil, day(t, "2026-12-26")).Plan; plan[0].Amount != 106000 {
		t.Errorf("partly saved before tracking = %+v", plan[0])
	}
	// The plan begins in January, and January's saving came in December.
	goal.Targets[0].StartsOn = day(t, "2027-01-01")
	flows = []Flow{saving(t, 1, "2026-12-29", 10000)}
	if plan := goal.Outlook(fund, flows, nil, day(t, "2027-01-05")).Plan; plan[0].Amount != 110000 || plan[1].Amount != 110000 || plan[2].Amount != 120000 {
		t.Errorf("saved early = %+v", plan[:3])
	}
}

func TestPlanPathWithInvestmentsAddedLater(t *testing.T) {
	target := day(t, "2027-12-31")
	goal := Goal{Frequency: Yearly, TargetAmount: 500000, TargetDate: &target, Targets: []Target{{day(t, "2026-04-01"), false, 120000}}}
	funds := []Investment{
		{ID: 1, OpenedOn: day(t, "2027-01-10"), OpeningValue: 50000},
		{ID: 2, OpenedOn: day(t, "2027-03-10"), OpeningValue: 70000},
	}
	plan := goal.Outlook(funds, nil, nil, day(t, "2027-06-15")).Plan
	// Tracking began in January, so the plan's months before that are not in the line.
	if len(plan) != 12 || plan[0].Amount != 60000 || plan[2].Amount != 150000 || plan[11].Amount != 240000 {
		t.Errorf("plan = %+v", plan)
	}
	// Without an investment, the money still adds up from now on.
	plan = goal.Outlook(nil, nil, nil, day(t, "2027-06-15")).Plan
	if len(plan) != 7 || plan[6].Amount != 70000 {
		t.Errorf("plan without investments = %+v", plan)
	}
}

func TestOutlookWithGrowth(t *testing.T) {
	target := day(t, "2037-01-01")
	goal := Goal{TargetAmount: 10000000, TargetDate: &target}
	fund := []Investment{{ID: 1, OpenedOn: day(t, "2027-01-01"), OpeningInvested: 1000000, OpeningValue: 1000000, ExpectedReturn: 1000}}
	o := goal.Outlook(fund, nil, nil, day(t, "2027-01-01"))
	// 10% for ten years turns 10 lakh into 25.94 lakh.
	if o.Expected != 2593742 {
		t.Errorf("expected = %d", o.Expected)
	}
	if o.Needed < 36800 || o.Needed > 37100 {
		t.Errorf("needed = %d", o.Needed)
	}
	last := o.Path[len(o.Path)-1]
	if len(o.Path) != 121 || last.Needed < 10000000 || last.Needed > 10000300 || !last.On.Equal(target) {
		t.Errorf("last of %d points = %+v", len(o.Path), last)
	}

	goal.TargetAmount = 2000000 // growth alone is enough
	if got := goal.Outlook(fund, nil, nil, day(t, "2027-01-01")); got.Needed != 0 {
		t.Errorf("needed = %d; want 0", got.Needed)
	}
}

func TestOutlookBeforeAnyHistory(t *testing.T) {
	past := day(t, "2025-01-01")
	goal := Goal{Frequency: Yearly, TargetAmount: 100, TargetDate: &past, Targets: []Target{{day(t, "2026-04-01"), false, 120000}}}
	o := goal.Outlook(nil, nil, nil, day(t, "2026-12-25"))
	if o.Pace != 10000 || !o.PaceIsPlan || o.Behind != 0 || len(o.Path) != 0 || len(o.History) != 0 {
		t.Errorf("outlook = %+v", o)
	}
	if empty := (Goal{}).Outlook(nil, nil, nil, time.Now()); len(empty.Periods) != 0 || empty.PaceIsPlan {
		t.Errorf("without a plan = %+v", empty)
	}
}

func TestCompareSpending(t *testing.T) {
	food := func(amount Rupees) CategoryTotal { return CategoryTotal{CategoryID: 1, Name: "Food", Amount: amount} }
	fuel := func(amount Rupees) CategoryTotal { return CategoryTotal{CategoryID: 2, Name: "Fuel", Amount: amount} }
	// The first month has nothing recorded, so the average is over two months.
	got := CompareSpending([][]CategoryTotal{{}, {food(100)}, {food(300), fuel(80)}, {food(500)}})
	if len(got) != 2 || got[0].Amount != 500 || got[0].Previous != 300 || got[0].Average != 200 {
		t.Fatalf("changes = %+v", got)
	}
	if got[1].Name != "Fuel" || got[1].Amount != 0 || got[1].Average != 40 {
		t.Errorf("fuel = %+v", got[1])
	}
	if CompareSpending(nil) != nil {
		t.Error("no months should give no changes")
	}
}

func TestEachInvestmentGrowsAtItsOwnRate(t *testing.T) {
	target := day(t, "2029-02-01")
	goal := Goal{TargetAmount: 10000000, TargetDate: &target}
	opened := day(t, "2026-12-24")
	funds := []Investment{
		{ID: 1, OpenedOn: opened, OpeningInvested: 1000000, OpeningValue: 1000000, ExpectedReturn: 700},
		{ID: 2, OpenedOn: opened, OpeningInvested: 1000000, OpeningValue: 1000000, ExpectedReturn: 1000},
		{ID: 3, OpenedOn: opened, ExpectedReturn: 1000, Archived: true},
	}
	interest := saving(t, 1, "2027-01-20", 10000)
	interest.Interest = true
	// Only the second received money, so it is expected to receive all that comes.
	o := goal.Outlook(funds, []Flow{saving(t, 2, "2027-01-10", 12000), interest}, nil, day(t, "2027-02-01"))
	if o.Pace != 12000 || len(o.Parts) != 2 {
		t.Fatalf("pace = %d, parts = %+v", o.Pace, o.Parts)
	}
	first, second := o.Parts[0], o.Parts[1]
	// 10,10,000 for two years at 7% is 11,56,349: the second year also earns on the first's interest.
	if first.Value != 1010000 || first.Monthly != 0 || first.Expected != 1156349 || first.Growth != 146349 {
		t.Errorf("first = %+v", first)
	}
	if second.Monthly != 12000 || second.Expected <= 1012000*121/100+24*12000 || second.Growth != second.Expected-1012000-24*12000 {
		t.Errorf("second = %+v", second)
	}
	if sum := first.Expected + second.Expected; o.Expected < sum-1 || o.Expected > sum+1 {
		t.Errorf("expected = %d; the parts add up to %d", o.Expected, sum)
	}
}

func TestInterest(t *testing.T) {
	ppf := Investment{ID: 1, OpenedOn: day(t, "2026-12-24"), OpeningInvested: 1600000, OpeningValue: 1600000}
	interest := saving(t, 1, "2027-04-01", 112000)
	interest.Interest = true
	flows := []Flow{saving(t, 1, "2027-02-05", 50000), interest}
	if p := ppf.Position(flows, nil); p.Invested != 1650000 || p.Value != 1762000 {
		t.Errorf("position = %+v", p)
	}
	h := ppf.History(flows, nil)
	if len(h) != 2 || h[1].Value != 1762000 || h[1].Added != 50000 || h[1].Gain != 112000 {
		t.Errorf("history = %+v", h)
	}
	// A value entered on or after that day already includes the interest.
	values := []Valuation{{1, day(t, "2027-04-01"), 1765000}}
	if p := ppf.Position(flows, values); p.Value != 1765000 {
		t.Errorf("value = %d", p.Value)
	}
	if h := ppf.History(flows, values); len(h) != 2 || h[1].Gain != 115000 {
		t.Errorf("history with a value = %+v", h)
	}
	if (Goal{Frequency: Yearly}).CountsIn(interest, day(t, "2027-04-01")) {
		t.Error("interest must not count towards the plan")
	}
}
