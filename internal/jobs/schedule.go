package jobs

import (
	"errors"
	"fmt"
	"time"
)

const (
	minEvery    = time.Minute
	dailyLayout = "15:04"
)

// Schedule is when a job runs by itself, the zero value being never.
type Schedule struct {
	every        time.Duration
	daily        bool
	days         int
	hour, minute int
}

// NewSchedule reads a period or an hour of each day, one of them at most.
func NewSchedule(every time.Duration, daily string) (Schedule, error) {
	switch {
	case every != 0 && daily != "":
		return Schedule{}, errors.New("both Every and Daily")
	case every != 0 && every < minEvery:
		return Schedule{}, fmt.Errorf("period %s: less than %s", every, minEvery)
	case daily == "":
		return Schedule{every: every}, nil
	}
	at, err := time.Parse(dailyLayout, daily)
	if err != nil || len(daily) != len(dailyLayout) {
		return Schedule{}, fmt.Errorf("daily time %q: not an hour as %q", daily, dailyLayout)
	}
	return Schedule{daily: true, hour: at.Hour(), minute: at.Minute()}, nil
}

// EveryDays spaces the runs of an hour by so many days after one that succeeded, 0 being each day.
func (s Schedule) EveryDays(days int) Schedule {
	s.days = days
	return s
}

// AfterSuccess is the earliest a job is due after a run started at t that succeeded, zero for a
// schedule of no hour.
func (s Schedule) AfterSuccess(t time.Time) time.Time {
	if !s.daily {
		return time.Time{}
	}
	year, month, day := s.dayAfter(t).Date()
	return time.Date(year, month, day+max(s.days, 1)-1, s.hour, s.minute, 0, 0, time.Local)
}

// Next is when the job is due, from its last start, zero when it never ran: now for a time missed,
// zero for a job that never runs by itself.
func (s Schedule) Next(last, now time.Time) time.Time {
	var due time.Time
	switch {
	case s.daily && last.IsZero():
		due = s.dayAfter(now)
	case s.daily:
		due = s.dayAfter(last)
	case s.every == 0:
		return time.Time{}
	case !last.IsZero():
		due = last.Add(s.every)
	}
	return later(due, now)
}

// dayAfter is the first time the hour comes after t, in the server's local time.
func (s Schedule) dayAfter(t time.Time) time.Time {
	year, month, day := t.In(time.Local).Date()
	at := time.Date(year, month, day, s.hour, s.minute, 0, 0, time.Local)
	if !at.After(t) {
		at = time.Date(year, month, day+1, s.hour, s.minute, 0, 0, time.Local)
	}
	return at
}

func later(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}
