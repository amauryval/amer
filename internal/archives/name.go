package archives

import (
	"cmp"
	"regexp"
	"strconv"
	"time"
)

// Reason is why an archive was made.
type Reason string

// The reasons of an archive.
const (
	Night   Reason = "night"
	Asked   Reason = "asked"
	Restore Reason = "restore"
	Change  Reason = "change"
)

const (
	stampLayout = "20060102T150405Z"
	extension   = ".zip"
)

var namePattern = regexp.MustCompile(`^(\d{8}T\d{6}Z)-(night|asked|restore|change)(?:-([1-9]\d{0,3}))?\.zip$`)

// Name is what the name of an archive says.
type Name struct {
	MadeAt time.Time
	Reason Reason
	// Rank tells apart the archives of one second, 0 for the first.
	Rank int
}

// ParseName reads the name of an archive, false for any other text.
func ParseName(text string) (Name, bool) {
	parts := namePattern.FindStringSubmatch(text)
	if parts == nil {
		return Name{}, false
	}
	madeAt, err := time.Parse(stampLayout, parts[1])
	if err != nil {
		return Name{}, false
	}
	rank, _ := strconv.Atoi(parts[3])
	return Name{MadeAt: madeAt, Reason: Reason(parts[2]), Rank: rank}, true
}

func (n Name) String() string {
	text := n.MadeAt.UTC().Format(stampLayout) + "-" + string(n.Reason)
	if n.Rank > 0 {
		text += "-" + strconv.Itoa(n.Rank)
	}
	return text + extension
}

// latestFirst orders the names from the most recent.
func latestFirst(a, b Name) int {
	return cmp.Or(b.MadeAt.Compare(a.MadeAt), cmp.Compare(b.Rank, a.Rank), cmp.Compare(a.Reason, b.Reason))
}
