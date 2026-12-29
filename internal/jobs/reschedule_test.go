package jobs

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/store"
)

func Test_Scheduler_Reschedule(t *testing.T) {
	cases := []struct {
		name       string
		missing    bool
		stopped    bool
		running    bool
		scheduled  bool
		state      store.JobState
		priorDaily string
		priorDays  int
		daily      string
		days       int
		invalid    bool
		wantErr    error
		wantDay    int
		wantHour   int
	}{
		{name: "an hour not in the form", state: store.JobDone, daily: "24:00", days: 7, invalid: true},
		{name: "an hour of one digit", state: store.JobDone, daily: "3:00", days: 7, invalid: true},
		{name: "a job not declared", missing: true, daily: "09:00", days: 7, wantErr: store.ErrNotFound},
		{name: "a stopped scheduler", stopped: true, daily: "09:00", days: 7, wantErr: store.ErrClosed},
		{name: "the same hour and days keep the next time", state: store.JobDone, daily: "15:00", days: 7, wantDay: 7, wantHour: 15},
		{name: "an hour and days changed after a success", state: store.JobDone, daily: "09:00", days: 7, wantDay: 7, wantHour: 9},
		{name: "days changed after a change", state: store.JobDone, priorDaily: "09:00", priorDays: 7, daily: "09:00", days: 1, wantDay: 1, wantHour: 9},
		{name: "an hour changed with no run waits for its next coming", daily: "18:00", days: 7, wantHour: 18},
		{name: "an hour changed after a failed run waits for its next coming", state: store.JobFailed, daily: "18:00", days: 7, wantHour: 18},
		{name: "an hour passed today waits for tomorrow and runs nothing", daily: "09:00", days: 7, scheduled: true, wantDay: 1, wantHour: 9},
		{name: "the hour now waits for tomorrow and runs nothing", daily: "15:00", days: 1, scheduled: true, wantDay: 1, wantHour: 15},
		{name: "a job under way is not disturbed", running: true, daily: "15:00", days: 1, wantDay: 1, wantHour: 15},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				setupNoon()
				time.Sleep(3 * time.Hour)
				storage := &fakeStorage{}
				if c.state != "" {
					storage.runs = []store.JobRecord{{ID: "old", Job: "a", StartedAt: dayAt(0, 15), StartedBy: store.StartedBySchedule, State: c.state}}
				}
				s := setupScheduler(t, storage, setupDailyJob("a", "15:00", 7, untilStopped))
				job := "a"
				if c.missing {
					job = "missing"
				}
				if c.priorDaily != "" {
					require.NoError(t, s.Reschedule("a", c.priorDaily, c.priorDays))
				}
				if c.running {
					require.NoError(t, s.Start("a", store.StartedByAdministrator))
					synctest.Wait()
				}
				if c.scheduled {
					s.Schedule()
				}
				if c.stopped {
					s.Stop(time.Minute)
				}

				beforeDaily, beforeDays, beforeNext := scheduled(s, "a")
				err := s.Reschedule(job, c.daily, c.days)
				if c.invalid {
					assert.Error(t, err)
				} else {
					assertErr(t, c.wantErr, err)
				}

				gotDaily, gotDays, gotNext := scheduled(s, "a")
				if c.invalid || c.wantErr != nil {
					assert.Equal(t, beforeDaily, gotDaily)
					assert.Equal(t, beforeDays, gotDays)
					assert.True(t, beforeNext.Equal(gotNext), "next %v, want %v", gotNext, beforeNext)
				} else {
					assert.Equal(t, c.daily, gotDaily)
					assert.Equal(t, c.days, gotDays)
					assert.True(t, dayAt(c.wantDay, c.wantHour).Equal(gotNext), "next %v, want %v", gotNext, dayAt(c.wantDay, c.wantHour))
				}
				if c.scheduled {
					synctest.Wait()
					assert.Empty(t, keptRuns(t, storage))
				}
				if c.running {
					assert.NotNil(t, listed(t, s)[0].Running)
					assert.NoError(t, s.Cancel("a"))
				}
				s.Stop(time.Minute)
			})
		})
	}
}

func setupNoon() {
	start := time.Now()
	y, m, d := start.In(time.Local).Date()
	noon := time.Date(y, m, d, 12, 0, 0, 0, time.Local)
	if noon.Before(start) {
		noon = noon.AddDate(0, 0, 1)
	}
	time.Sleep(noon.Sub(start))
}

func dayAt(days, hour int) time.Time {
	y, m, d := time.Now().In(time.Local).Date()
	return time.Date(y, m, d+days, hour, 0, 0, 0, time.Local)
}

func scheduled(s *Scheduler, name string) (string, int, time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e := s.entries[name]
	return e.job.Daily, e.job.Days, e.next
}
