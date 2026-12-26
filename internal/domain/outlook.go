package domain

import (
	"cmp"
	"math"
	"slices"
	"time"
)

const (
	monthsPerYear = 12
	// shownPeriods is how many plan periods an outlook lists.
	shownPeriods = 12
	// paceMonths is how many finished months the saving pace is averaged over. A year
	// evens out yearly deposits such as PPF.
	paceMonths = 12
	// historyMonths is how far back an outlook shows what a goal was worth.
	historyMonths = 60
	// makeUpMonths is how many months a missed amount is spread over.
	makeUpMonths = 6
)

// PlanPeriod compares what was planned for a month or year with what was saved.
type PlanPeriod struct {
	StartsOn time.Time
	EndsOn   time.Time
	Planned  Rupees
	Saved    Rupees
	// Open is true for the current period, which can still catch up.
	Open bool
}

// PathPoint is where a goal should be, and is expected to be, on a day.
type PathPoint struct {
	On       time.Time
	Needed   Rupees
	Expected Rupees
}

// MakeUp is how to get back on plan after saving less than planned.
type MakeUp struct {
	// Now is one payment that covers what was missed and the growth it would have earned.
	Now Rupees
	// Monthly is the extra to save in each of the next Months instead.
	Monthly Rupees
	Months  int
	// Cost is how much less there would be on the target date if nothing is made up.
	Cost Rupees
}

// Part is what one investment is expected to bring to a goal.
type Part struct {
	Investment Investment
	Value      Rupees
	// Monthly is its share of the goal's pace.
	Monthly  Rupees
	Expected Rupees
	// Growth is how much of Expected is neither today's value nor money still to be added.
	Growth Rupees

	weight float64
}

// Outlook is how a goal is doing against its plan and where it is heading.
type Outlook struct {
	Value   Rupees
	Periods []PlanPeriod
	// Behind is the shortfall over all finished periods, or negative if ahead.
	Behind Rupees
	// MakeUp is zero unless behind.
	MakeUp MakeUp
	// Pace is the average saved in a finished month. If none has finished, it is the
	// plan's amount and PaceIsPlan is true.
	Pace       Rupees
	PaceIsPlan bool
	History    []DatedAmount
	// Needed is the monthly saving that reaches the target on time, and Expected is the
	// value on the target date at the current pace. Path is empty without a future target.
	Needed   Rupees
	Expected Rupees
	Path     []PathPoint
	// Plan is what the goal would be worth if the plan is always followed, from when it
	// began until the target date.
	Plan  []DatedAmount
	Parts []Part
}

// Outlook works out the outlook of a goal from its investments. Flows and values may
// include those of other investments.
func (g Goal) Outlook(investments []Investment, flows []Flow, values []Valuation, today time.Time) Outlook {
	mine := func(id int64) bool {
		return slices.ContainsFunc(investments, func(i Investment) bool { return i.ID == id })
	}
	flows = slices.DeleteFunc(slices.Clone(flows), func(f Flow) bool { return !mine(f.InvestmentID) })

	var o Outlook
	periods := g.planPeriods(flows, today)
	o.Periods = periods[max(0, len(periods)-shownPeriods):]
	saved := map[int64]Rupees{}
	o.Pace, o.PaceIsPlan = g.pace(investments, flows, saved, today)
	o.History = worthOverTime(investments, flows, values, today)
	if len(o.History) > 0 {
		o.Value = o.History[len(o.History)-1].Amount
	}
	o.Parts = parts(investments, flows, values, saved)
	months := g.project(&o, today)
	o.Behind, o.MakeUp = makeUp(periods, o.Parts, months, today)
	if months > 0 {
		o.Plan = g.planPath(investments, o.Parts, flows, values, today)
	}
	return o
}

func (g Goal) planPeriods(flows []Flow, today time.Time) (periods []PlanPeriod) {
	if g.Frequency == "" || len(g.Targets) == 0 {
		return nil
	}
	current, _ := g.Period(today)
	for start, end := g.Period(g.planStart()); !start.After(current); start, end = g.Period(end) {
		p := PlanPeriod{StartsOn: start, EndsOn: end.AddDate(0, 0, -1), Planned: g.Planned(start), Open: start.Equal(current)}
		for _, f := range flows {
			if g.CountsIn(f, start) {
				p.Saved += f.Amount
			}
		}
		periods = append(periods, p)
	}
	return periods
}

// planStart returns the day of the plan's earliest amount.
func (g Goal) planStart() time.Time {
	return slices.MinFunc(g.Targets, func(a, b Target) int { return a.StartsOn.Compare(b.StartsOn) }).StartsOn
}

// plannedIn returns what the plan expects in a month. A yearly amount is spread evenly.
func (g Goal) plannedIn(month time.Time) Rupees {
	start, _ := g.Period(month)
	if g.Frequency == Yearly {
		return g.Planned(start) / monthsPerYear
	}
	return g.Planned(start)
}

// makeUp returns the shortfall over the finished periods and how to make up for it. It is
// given the months left until the target date, or zero without one.
func makeUp(periods []PlanPeriod, parts []Part, left int, today time.Time) (behind Rupees, m MakeUp) {
	// grown is what one rupee of new money becomes, divided the way new money usually is.
	grown := func(months int) float64 {
		if len(parts) == 0 {
			return 1
		}
		var total float64
		for _, p := range parts {
			total += p.weight * math.Pow(p.Investment.monthlyGrowth(), float64(months))
		}
		return total
	}
	var missed float64
	for _, p := range periods {
		if !p.Open {
			behind += p.Planned - p.Saved
			missed += float64(p.Planned-p.Saved) * grown(monthsBetween(p.EndsOn, today))
		}
	}
	if behind <= 0 {
		return behind, m
	}
	// Extra saved early can outgrow a later miss, but the miss itself still has to be paid.
	missed = max(missed, float64(behind))
	m.Now, m.Months = Rupees(math.Ceil(missed)), makeUpMonths
	if left > 0 {
		m.Months = min(makeUpMonths, left)
		m.Cost = Rupees(math.Round(missed * grown(left)))
	}
	var paid float64
	for n := range m.Months {
		paid += grown(n)
	}
	m.Monthly = Rupees(math.Ceil(missed * grown(m.Months) / paid))
	return behind, m
}

// planPath follows the plan month by month until the target date. It starts from what the
// goal was worth when the plan or the tracking began, whichever came later. An investment
// added later joins with its opening value.
func (g Goal) planPath(investments []Investment, parts []Part, flows []Flow, values []Valuation, today time.Time) []DatedAmount {
	if g.Frequency == "" || len(g.Targets) == 0 {
		return nil
	}
	month := MonthOf(g.planStart()).FirstDay()
	opened := today
	for _, i := range investments {
		if i.OpenedOn.Before(opened) {
			opened = i.OpenedOn
		}
	}
	if tracked := MonthOf(opened).FirstDay(); month.Before(tracked) {
		month = tracked
	}

	worth := make([]float64, len(investments))
	var unplaced float64 // planned money with no investment to go into yet
	total := func(on time.Time) DatedAmount {
		sum := unplaced
		for _, w := range worth {
			sum += w
		}
		return DatedAmount{on, max(0, Rupees(math.Round(sum)))}
	}
	start := month.AddDate(0, 0, -1)
	for n, i := range investments {
		if i.OpenedOn.Before(month) {
			worth[n] = float64(i.ValueOn(start, flows, values))
		}
	}
	// early is what was saved for a month but is already in the worth the line starts from.
	early := func(month time.Time) (sum Rupees) {
		for _, f := range flows {
			for _, i := range investments {
				started := f.On.Before(i.OpenedOn) || !f.On.After(start)
				if f.InvestmentID == i.ID && started && !f.Interest && f.Month.FirstDay().Equal(month) {
					sum += f.Amount
				}
			}
		}
		return sum
	}
	var path []DatedAmount
	if opened.Before(month) {
		path = append(path, total(start))
	}
	for ; !month.After(*g.TargetDate); month = month.AddDate(0, 1, 0) {
		next := month.AddDate(0, 1, 0)
		planned := float64(max(0, g.plannedIn(month)-max(0, early(month))))
		if len(parts) == 0 {
			unplaced += planned
		}
		for n, i := range investments {
			worth[n] *= i.monthlyGrowth()
			if !i.OpenedOn.Before(month) && i.OpenedOn.Before(next) {
				worth[n] += float64(i.OpeningValue)
			}
			for _, p := range parts {
				if p.Investment.ID == i.ID {
					worth[n] += planned * p.weight
				}
			}
		}
		path = append(path, total(g.monthEnd(month)))
	}
	return path[max(0, len(path)-monthsBetween(today, *g.TargetDate)-historyMonths):]
}

// monthEnd returns the last day of a month, or the target date if that comes first.
func (g Goal) monthEnd(month time.Time) time.Time {
	end := month.AddDate(0, 1, -1)
	if g.TargetDate.Before(end) {
		return *g.TargetDate
	}
	return end
}

// pace also adds what went into each investment to savedIn.
func (g Goal) pace(investments []Investment, flows []Flow, savedIn map[int64]Rupees, today time.Time) (pace Rupees, isPlan bool) {
	if len(investments) > 0 {
		opened := investments[0].OpenedOn
		for _, i := range investments {
			if i.OpenedOn.Before(opened) {
				opened = i.OpenedOn
			}
		}
		// The month tracking began is incomplete, so it does not count.
		first, current := MonthOf(opened).Next().FirstDay(), MonthOf(today).FirstDay()
		if earliest := current.AddDate(0, -paceMonths, 0); first.Before(earliest) {
			first = earliest
		}
		if months := monthsBetween(first, current); months > 0 {
			var saved Rupees
			for _, f := range flows {
				if month := f.Month.FirstDay(); !f.Interest && !month.Before(first) && month.Before(current) {
					saved += f.Amount
					savedIn[f.InvestmentID] += f.Amount
				}
			}
			return saved / Rupees(months), false
		}
	}
	month := today
	if len(g.Targets) > 0 && g.planStart().After(today) {
		month = g.planStart() // the plan is yet to begin
	}
	planned := g.plannedIn(month)
	return planned, planned > 0
}

// worthOverTime returns the total worth at each month end since tracking began, and today.
func worthOverTime(investments []Investment, flows []Flow, values []Valuation, today time.Time) []DatedAmount {
	if len(investments) == 0 {
		return nil
	}
	var history []DatedAmount
	month := MonthOf(today).FirstDay().AddDate(0, -historyMonths, 0)
	for ; ; month = month.AddDate(0, 1, 0) {
		on := month.AddDate(0, 1, -1)
		last := !on.Before(today)
		if last {
			on = today
		}
		tracked := false
		var worth Rupees
		for _, i := range investments {
			if !i.OpenedOn.After(on) {
				tracked = true
				worth += i.ValueOn(on, flows, values)
			}
		}
		if tracked {
			history = append(history, DatedAmount{on, worth})
		}
		if last {
			return history
		}
	}
}

// ValueOn returns what an investment was worth at the end of a day.
func (i Investment) ValueOn(on time.Time, flows []Flow, values []Valuation) Rupees {
	flows = slices.DeleteFunc(slices.Clone(flows), func(f Flow) bool { return f.On.After(on) })
	values = slices.DeleteFunc(slices.Clone(values), func(v Valuation) bool { return v.On.After(on) })
	return i.Position(flows, values).Value
}

// parts splits a goal between its open investments. New money is divided the way it was
// saved lately, or else by what each is worth, or else equally.
func parts(investments []Investment, flows []Flow, values []Valuation, saved map[int64]Rupees) []Part {
	var parts []Part
	var bySaving, byValue float64
	for _, i := range investments {
		if i.Archived {
			continue
		}
		p := Part{Investment: i, Value: i.Position(flows, values).Value}
		bySaving += float64(max(0, saved[i.ID]))
		byValue += float64(max(0, p.Value))
		parts = append(parts, p)
	}
	for n := range parts {
		p := &parts[n]
		switch {
		case bySaving > 0:
			p.weight = float64(max(0, saved[p.Investment.ID])) / bySaving
		case byValue > 0:
			p.weight = float64(max(0, p.Value)) / byValue
		default:
			p.weight = 1 / float64(len(parts))
		}
	}
	return parts
}

// monthlyGrowth is what a rupee becomes in a month at the expected yearly return.
func (i Investment) monthlyGrowth() float64 {
	return math.Pow(1+float64(i.ExpectedReturn)/rateScale, 1.0/monthsPerYear)
}

// after returns the worth after some months of adding the part's share of a monthly saving.
// Interest compounds: each year's return is earned on the earlier returns too.
func (p Part) after(months int, monthly Rupees) float64 {
	rate := p.Investment.monthlyGrowth() - 1
	growth, deposits := math.Pow(1+rate, float64(months)), float64(months)
	if rate > 0 {
		deposits = (growth - 1) / rate
	}
	return float64(p.Value)*growth + float64(monthly)*p.weight*deposits
}

// project fills in where the goal is heading. It returns the months left until the target
// date, or zero if there is nothing to head for.
func (g Goal) project(o *Outlook, today time.Time) (months int) {
	if g.TargetDate == nil || g.TargetAmount == 0 {
		return 0
	}
	months = monthsBetween(today, *g.TargetDate)
	if months <= 0 {
		return 0
	}
	projected := o.Parts
	if len(projected) == 0 {
		projected = []Part{{weight: 1}} // a plan with nothing to invest in yet
	}
	after := func(n int, monthly Rupees) Rupees {
		var total float64
		for _, p := range projected {
			total += p.after(n, monthly)
		}
		return max(0, Rupees(math.Round(total)))
	}
	for n := range o.Parts {
		p := &o.Parts[n]
		added := float64(o.Pace) * p.weight
		expected := p.after(months, o.Pace)
		p.Monthly, p.Expected = Rupees(math.Round(added)), max(0, Rupees(math.Round(expected)))
		p.Growth = Rupees(math.Round(expected - float64(p.Value) - added*float64(months)))
	}
	if missing := g.TargetAmount - after(months, 0); missing > 0 {
		o.Needed = Rupees(math.Ceil(float64(missing) / (float64(after(months, MaxAmount)-after(months, 0)) / float64(MaxAmount))))
	}
	o.Expected = after(months, o.Pace)
	for n := range months + 1 {
		on := today
		if n > 0 {
			on = g.monthEnd(MonthOf(today).FirstDay().AddDate(0, n, 0))
		}
		o.Path = append(o.Path, PathPoint{on, after(n, o.Needed), after(n, o.Pace)})
	}
	return months
}

// monthsBetween counts calendar months from one date's month to another's.
func monthsBetween(from, to time.Time) int {
	return (to.Year()-from.Year())*monthsPerYear + int(to.Month()) - int(from.Month())
}

// CategoryChange compares a month's spending in a category with the months before it.
type CategoryChange struct {
	CategoryTotal
	Previous Rupees
	// Average is over the months before that have any spending recorded.
	Average Rupees
	Within  []CategoryChange
}

// CompareSpending compares a month with the ones before it. Months are oldest first and the
// last is the one compared. Categories come in order of the largest amount.
func CompareSpending(months [][]CategoryTotal) []CategoryChange {
	recorded := Rupees(0)
	for _, month := range months[:max(0, len(months)-1)] {
		if len(month) > 0 {
			recorded++
		}
	}
	return compareSpending(months, max(1, recorded))
}

func compareSpending(months [][]CategoryTotal, recorded Rupees) []CategoryChange {
	var changes []CategoryChange
	// parts holds each category's own division, by month.
	parts := map[int64][][]CategoryTotal{}
	last := len(months) - 1
	for n, month := range months {
		for _, c := range month {
			at := slices.IndexFunc(changes, func(o CategoryChange) bool { return o.CategoryID == c.CategoryID })
			if at < 0 {
				changes = append(changes, CategoryChange{CategoryTotal: CategoryTotal{CategoryID: c.CategoryID, Name: c.Name}})
				at = len(changes) - 1
				parts[c.CategoryID] = make([][]CategoryTotal, len(months))
			}
			parts[c.CategoryID][n] = c.Within
			switch n {
			case last:
				changes[at].Amount = c.Amount
			case last - 1:
				changes[at].Previous = c.Amount
				fallthrough
			default:
				changes[at].Average += c.Amount
			}
		}
	}
	for n := range changes {
		c := &changes[n]
		c.Average /= recorded
		c.Within = compareSpending(parts[c.CategoryID], recorded)
	}
	slices.SortFunc(changes, func(a, b CategoryChange) int {
		return cmp.Or(cmp.Compare(b.Amount, a.Amount), cmp.Compare(a.CategoryID, b.CategoryID))
	})
	return changes
}
