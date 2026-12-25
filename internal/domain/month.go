package domain

import (
	"fmt"
	"time"
)

// SalaryCutoffDay is the day from which a salary, and money invested from it, counts for the
// next month.
const SalaryCutoffDay = 25

// ErrInvalidMonth is returned for text that is not a YYYY-MM month.
var ErrInvalidMonth = ValidationError("month must look like 2027-01")

// BudgetMonth is a calendar month used for reporting.
type BudgetMonth struct {
	Year  int
	Month time.Month
}

// String formats the month as YYYY-MM.
func (m BudgetMonth) String() string { return fmt.Sprintf("%04d-%02d", m.Year, int(m.Month)) }

// Next returns the following month.
func (m BudgetMonth) Next() BudgetMonth {
	if m.Month == time.December {
		return BudgetMonth{m.Year + 1, time.January}
	}
	return BudgetMonth{m.Year, m.Month + 1}
}

// ParseBudgetMonth reads a YYYY-MM month.
func ParseBudgetMonth(text string) (BudgetMonth, error) {
	t, err := time.Parse("2006-01", text)
	if err != nil {
		return BudgetMonth{}, ErrInvalidMonth
	}
	return BudgetMonth{t.Year(), t.Month()}, nil
}

// MonthOf returns the calendar month that contains date.
func MonthOf(date time.Time) BudgetMonth { return BudgetMonth{date.Year(), date.Month()} }

// SalaryMonth returns the month that a salary received on date pays for. Salary may arrive
// at the end of the previous month or on the 1st. Money invested follows the same rule, so
// that it lands in the same month as the salary it came from.
func SalaryMonth(date time.Time) BudgetMonth {
	if date.Day() >= SalaryCutoffDay {
		return MonthOf(date).Next()
	}
	return MonthOf(date)
}

// FirstDay returns the first day of the month in UTC.
func (m BudgetMonth) FirstDay() time.Time {
	return time.Date(m.Year, m.Month, 1, 0, 0, 0, 0, time.UTC)
}
