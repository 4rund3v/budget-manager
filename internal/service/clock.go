package service

import "time"

// Clock returns today's date at midnight UTC, the form in which all dates are kept.
type Clock func() time.Time

// ClockIn returns a Clock that decides what day it is in zone.
func ClockIn(zone *time.Location, now func() time.Time) Clock {
	return func() time.Time {
		year, month, day := now().In(zone).Date()
		return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	}
}
