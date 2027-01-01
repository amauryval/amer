package archives

import (
	"slices"
	"time"
)

const (
	keptDays   = 7
	keptWeeks  = 4
	keptOthers = 5
)

// Retention counts occupied days, occupied ISO weeks and other archives to keep.
type Retention struct {
	Days, Weeks, Others int
}

// Surplus names what is no longer to be kept, the pinned ones counting for nothing. Of those of the
// night it keeps the last of each of the seven last local days that have one and of each of the four
// last weeks; of the others, the last five.
func Surplus(names []string, pinned map[string]bool) []string {
	return (Retention{Days: keptDays, Weeks: keptWeeks, Others: keptOthers}).Surplus(names, pinned)
}

// Surplus returns the unpinned archives outside the policy.
func (r Retention) Surplus(names []string, pinned map[string]bool) []string {
	var nights, others []Name
	for _, text := range names {
		name, ok := ParseName(text)
		if !ok || pinned[text] {
			continue
		}
		if name.Reason == Night {
			nights = append(nights, name)
		} else {
			others = append(others, name)
		}
	}
	slices.SortFunc(nights, latestFirst)
	slices.SortFunc(others, latestFirst)
	kept := map[string]bool{}
	keepLasts(kept, nights, r.Days, localDay)
	keepLasts(kept, nights, r.Weeks, localWeek)
	for _, name := range others[:min(len(others), r.Others)] {
		kept[name.String()] = true
	}
	var surplus []string
	for _, name := range slices.Concat(nights, others) {
		if !kept[name.String()] {
			surplus = append(surplus, name.String())
		}
	}
	return surplus
}

// keepLasts keeps the latest of each of the last periods that have one, names being latest first.
func keepLasts(kept map[string]bool, names []Name, periods int, periodOf func(time.Time) [2]int) {
	seen := map[[2]int]bool{}
	for _, name := range names {
		period := periodOf(name.MadeAt)
		if seen[period] {
			continue
		}
		if len(seen) == periods {
			return
		}
		seen[period] = true
		kept[name.String()] = true
	}
}

func localDay(t time.Time) [2]int {
	local := t.In(time.Local)
	return [2]int{local.Year(), local.YearDay()}
}

func localWeek(t time.Time) [2]int {
	year, week := t.In(time.Local).ISOWeek()
	return [2]int{year, week}
}
