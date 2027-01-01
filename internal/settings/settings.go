// Package settings holds the settings of the administration: each with a default, checked, kept in the
// database when it differs from it, and in memory once read.
package settings

import (
	"encoding/json"
	"regexp"
	"strconv"

	"github.com/amauryval/amer/internal/schema"
)

// The names of the settings.
const (
	MaxFileMBName    = "max_file_mb"
	ArchiveEveryName = "archive_every"
	ArchiveAtName    = "archive_at"
	RateLimitName    = "rate_limit"
	MapStyleName     = "map_style"
)

const (
	minFileMB    = 1
	maxFileMB    = 10_240
	minDays      = 1
	maxDays      = 30
	minRateLimit = 60
	maxRateLimit = 100_000

	hourPattern = `^([01][0-9]|2[0-3]):[0-5][0-9]$`
	mebibyte    = 1 << 20
)

var hourForm = regexp.MustCompile(hourPattern)

// Values are the settings of an instance.
type Values struct {
	TileRate          int    `json:"tile_rate"`
	ExportRate        int    `json:"export_rate"`
	ExportConcurrent  int    `json:"export_concurrent"`
	SocketConcurrent  int    `json:"socket_concurrent"`
	ArchiveKeepDays   int    `json:"archive_keep_days"`
	ArchiveKeepWeeks  int    `json:"archive_keep_weeks"`
	ArchiveKeepOthers int    `json:"archive_keep_others"`
	UnheldDays        int    `json:"unheld_days"`
	JobHistory        int    `json:"job_history"`
	MapView           string `json:"map_view"`

	MaxFileMB    int    `json:"max_file_mb"`   // the largest file sent, in MiB
	ArchiveEvery int    `json:"archive_every"` // the days from one archive to the next
	ArchiveAt    string `json:"archive_at"`    // the hour of the archive, "15:04"
	RateLimit    int    `json:"rate_limit"`    // the requests a minute of one address, 0 for no limit
	MapStyle     string `json:"map_style"`     // the https address of the background of the maps, "" for none
}

// Default is what an instance has while nothing was changed.
func Default() Values {
	return Values{MaxFileMB: 50, ArchiveEvery: 1, ArchiveAt: "03:00", RateLimit: 300, MapStyle: defaultMapStyle,
		TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20,
	}
}

// MaxFileBytes is the largest file sent.
func (v Values) MaxFileBytes() int64 {
	return int64(v.MaxFileMB) * mebibyte
}

// setting is how one setting is read from the values, and set from what JSON gives.
type setting struct {
	get func(Values) any
	set func(v *Values, given any, problems *schema.Problems)
}

func boundedInt(name string, lowest, highest int64, field func(*Values) *int) setting {
	return setting{
		get: func(v Values) any { return *field(&v) },
		set: func(v *Values, given any, p *schema.Problems) {
			if n, ok := integer(name, given, p); ok && within(name, n, lowest, highest, p) {
				*field(v) = int(n)
			}
		},
	}
}

var byName = map[string]setting{
	"tile_rate":           boundedInt("tile_rate", 1200, 6000, func(v *Values) *int { return &v.TileRate }),
	"export_rate":         boundedInt("export_rate", 1, 60, func(v *Values) *int { return &v.ExportRate }),
	"export_concurrent":   boundedInt("export_concurrent", 1, 10, func(v *Values) *int { return &v.ExportConcurrent }),
	"socket_concurrent":   boundedInt("socket_concurrent", 100, 500, func(v *Values) *int { return &v.SocketConcurrent }),
	"archive_keep_days":   boundedInt("archive_keep_days", 1, 30, func(v *Values) *int { return &v.ArchiveKeepDays }),
	"archive_keep_weeks":  boundedInt("archive_keep_weeks", 1, 52, func(v *Values) *int { return &v.ArchiveKeepWeeks }),
	"archive_keep_others": boundedInt("archive_keep_others", 1, 30, func(v *Values) *int { return &v.ArchiveKeepOthers }),
	"unheld_days":         boundedInt("unheld_days", 1, 30, func(v *Values) *int { return &v.UnheldDays }),
	"job_history":         boundedInt("job_history", 20, 100, func(v *Values) *int { return &v.JobHistory }),
	"map_view":            {get: func(v Values) any { return v.MapView }, set: setMapView},

	MapStyleName: {
		get: func(v Values) any { return v.MapStyle },
		set: setMapStyle,
	},
	MaxFileMBName: {
		get: func(v Values) any { return v.MaxFileMB },
		set: func(v *Values, given any, p *schema.Problems) {
			if n, ok := integer(MaxFileMBName, given, p); ok && within(MaxFileMBName, n, minFileMB, maxFileMB, p) {
				v.MaxFileMB = int(n)
			}
		},
	},
	ArchiveEveryName: {
		get: func(v Values) any { return v.ArchiveEvery },
		set: func(v *Values, given any, p *schema.Problems) {
			if n, ok := integer(ArchiveEveryName, given, p); ok && within(ArchiveEveryName, n, minDays, maxDays, p) {
				v.ArchiveEvery = int(n)
			}
		},
	},
	ArchiveAtName: {
		get: func(v Values) any { return v.ArchiveAt },
		set: setArchiveAt,
	},
	RateLimitName: {
		get: func(v Values) any { return v.RateLimit },
		set: func(v *Values, given any, p *schema.Problems) {
			n, ok := integer(RateLimitName, given, p)
			if ok && (n == 0 || within(RateLimitName, n, minRateLimit, maxRateLimit, p)) {
				v.RateLimit = int(n)
			}
		},
	},
}

func setArchiveAt(v *Values, given any, p *schema.Problems) {
	hour, ok := given.(string)
	switch {
	case !ok:
		wrongType(ArchiveAtName, "string", p)
	case !hourForm.MatchString(hour):
		p.Add(ArchiveAtName, schema.CodePattern, map[string]any{"pattern": hourPattern})
	default:
		v.ArchiveAt = hour
	}
}

// integer reads a number decoded as written; one out of range is the furthest of its sign.
func integer(name string, given any, p *schema.Problems) (int64, bool) {
	number, ok := given.(json.Number)
	if !ok {
		wrongType(name, string(schema.Integer), p)
		return 0, false
	}
	n, err := strconv.ParseInt(string(number), 10, 64)
	if numberError, is := err.(*strconv.NumError); is && numberError.Err != strconv.ErrRange {
		wrongType(name, string(schema.Integer), p)
		return 0, false
	}
	return n, true
}

func within(name string, n, lowest, highest int64, p *schema.Problems) bool {
	switch {
	case n < lowest:
		p.Add(name, schema.CodeMin, map[string]any{"min": lowest})
	case n > highest:
		p.Add(name, schema.CodeMax, map[string]any{"max": highest})
	default:
		return true
	}
	return false
}

func wrongType(name, wanted string, p *schema.Problems) {
	p.Add(name, schema.CodeType, map[string]any{"type": wanted})
}
