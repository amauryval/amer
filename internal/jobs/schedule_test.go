package jobs

import (
	"testing"
	"time"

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
