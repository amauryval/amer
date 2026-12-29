package jobs

import (
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupClock(day, hour, minute int) time.Time {
	return time.Date(2026, time.January, day, hour, minute, 0, 0, time.Local)
}

func setupSchedule(t *testing.T, every time.Duration, daily string) Schedule {
	t.Helper()
	schedule, err := NewSchedule(every, daily)
	require.NoError(t, err)
	return schedule
}

func Test_NewSchedule(t *testing.T) {
	cases := []struct {
		name    string
		every   time.Duration
		daily   string
		wantErr bool
	}{
		{name: "neither: only when started"},
		{name: "a period of a minute", every: time.Minute},
		{name: "a daily hour", daily: "03:00"},
		{name: "both a period and a daily hour", every: time.Hour, daily: "03:00", wantErr: true},
		{name: "a period under a minute", every: 30 * time.Second, wantErr: true},
		{name: "a negative period", every: -time.Minute, wantErr: true},
		{name: "a daily hour of 24:00", daily: "24:00", wantErr: true},
		{name: "a daily hour without a leading zero", daily: "3:00", wantErr: true},
		{name: "a daily text that is no hour", daily: "x", wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := NewSchedule(c.every, c.daily)

			if c.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func Test_Schedule_AfterSuccess(t *testing.T) {
	paris, err := time.LoadLocation("Europe/Paris")
	require.NoError(t, err)
	local := time.Local
	time.Local = paris
	t.Cleanup(func() { time.Local = local })

	daily := setupSchedule(t, 0, "15:00")
	cases := []struct {
		name     string
		schedule Schedule
		started  time.Time
		want     time.Time
	}{
		{name: "a success at the hour is due 7 days later", schedule: daily.EveryDays(7), started: setupClock(10, 15, 0), want: setupClock(17, 15, 0)},
		{name: "a success before the hour is due at the hour of the sixth day after", schedule: daily.EveryDays(7), started: setupClock(10, 12, 0), want: setupClock(16, 15, 0)},
		{name: "a success after the hour is due at the hour 7 days later", schedule: daily.EveryDays(7), started: setupClock(10, 16, 0), want: setupClock(17, 15, 0)},
		{name: "an hour every day is due the next day", schedule: daily.EveryDays(1), started: setupClock(10, 15, 0), want: setupClock(11, 15, 0)},
		{name: "no days given is due the next day", schedule: daily.EveryDays(0), started: setupClock(10, 15, 0), want: setupClock(11, 15, 0)},
		{name: "the hour holds across the change of clocks", schedule: daily.EveryDays(7),
			started: time.Date(2026, time.March, 28, 15, 0, 0, 0, time.Local), want: time.Date(2026, time.April, 4, 15, 0, 0, 0, time.Local)},
		{name: "a schedule of no hour is never due", schedule: setupSchedule(t, time.Hour, "").EveryDays(7), started: setupClock(10, 15, 0)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := c.schedule.AfterSuccess(c.started)
			assert.True(t, c.want.Equal(got), "got %v, want %v", got, c.want)
		})
	}
}

func Test_Schedule_Next(t *testing.T) {
	now := setupClock(10, 10, 0)
	cases := []struct {
		name  string
		every time.Duration
		daily string
		last  time.Time
		want  time.Time
	}{
		{name: "no schedule: never due", want: time.Time{}},
		{name: "period, never run: due now", every: 5 * time.Minute, want: now},
		{name: "period, due a period after the last start", every: 5 * time.Minute, last: now.Add(-2 * time.Minute), want: now.Add(3 * time.Minute)},
		{name: "period, missed: due now", every: 5 * time.Minute, last: now.Add(-30 * time.Minute), want: now},
		{name: "daily, never run: the hour today", daily: "15:00", want: setupClock(10, 15, 0)},
		{name: "daily, never run and the hour passed: tomorrow", daily: "09:00", want: setupClock(11, 9, 0)},
		{name: "daily, never run at the very hour: tomorrow", daily: "10:00", want: setupClock(11, 10, 0)},
		{name: "daily, last start before the hour: the hour after it", daily: "15:00", last: setupClock(9, 15, 0), want: setupClock(10, 15, 0)},
		{name: "daily, missed since the last start: due now", daily: "15:00", last: setupClock(9, 8, 0), want: now},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			schedule := setupSchedule(t, c.every, c.daily)

			got := schedule.Next(c.last, now)

			assert.True(t, c.want.Equal(got), "want %v, got %v", c.want, got)
		})
	}
}
