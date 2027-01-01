package settings

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

var errStorage = errors.New("the database is closed")

type fakeStorage struct {
	mu     sync.Mutex
	kept   map[string]string
	err    error
	writes int
	ctxErr error
}

func setupStorage(kept map[string]string) *fakeStorage {
	storage := &fakeStorage{kept: map[string]string{}}
	maps.Copy(storage.kept, kept)
	return storage
}

func (f *fakeStorage) ReadSettings(context.Context) (map[string]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return nil, f.err
	}
	return maps.Clone(f.kept), nil
}

func (f *fakeStorage) WriteSettings(ctx context.Context, changed map[string]string, removed []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.writes++
	f.ctxErr = ctx.Err()
	if f.err != nil {
		return f.err
	}
	maps.Copy(f.kept, changed)
	for _, name := range removed {
		delete(f.kept, name)
	}
	return nil
}

func setupKeeper(t *testing.T, storage Storage) *Keeper {
	t.Helper()
	k, err := Open(t.Context(), storage, slog.New(slog.DiscardHandler))
	require.NoError(t, err)
	return k
}

func problem(path, code string, params map[string]any) schema.Problem {
	return schema.Problem{Path: path, Code: code, Params: params}
}

func Test_Open(t *testing.T) {
	cases := []struct {
		name       string
		kept       map[string]string
		storageErr error
		want       Values
		warned     []string
	}{
		{name: "nothing kept", want: Default()},
		{name: "a map style kept is read", kept: map[string]string{MapStyleName: `"https://a.test"`}, want: Values{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 50, ArchiveEvery: 1, ArchiveAt: "03:00", RateLimit: 300, MapStyle: "https://a.test"}},
		{name: "a map style kept as none is read as none", kept: map[string]string{MapStyleName: `""`}, want: Values{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 50, ArchiveEvery: 1, ArchiveAt: "03:00", RateLimit: 300}},
		{name: "a map style of the wrong type", kept: map[string]string{MapStyleName: "1"}, want: Default(), warned: []string{MapStyleName}},
		{name: "kept values are read", kept: map[string]string{MaxFileMBName: "20", ArchiveAtName: `"04:30"`, RateLimitName: "0"}, want: Values{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 20, ArchiveEvery: 1, ArchiveAt: "04:30", RateLimit: 0, MapStyle: defaultMapStyle}},
		{name: "a value of bad JSON", kept: map[string]string{MaxFileMBName: "{"}, want: Default(), warned: []string{MaxFileMBName}},
		{name: "a value of the wrong type", kept: map[string]string{RateLimitName: `"300"`}, want: Default(), warned: []string{RateLimitName}},
		{name: "a value out of bounds", kept: map[string]string{MaxFileMBName: "0"}, want: Default(), warned: []string{MaxFileMBName}},
		{name: "an hour out of the form", kept: map[string]string{ArchiveAtName: `"24:00"`}, want: Default(), warned: []string{ArchiveAtName}},
		{name: "an unknown setting", kept: map[string]string{"gone": "1"}, want: Default(), warned: []string{"gone"}},
		{name: "the others still read", kept: map[string]string{MaxFileMBName: "{", ArchiveAtName: `"04:30"`}, want: Values{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 50, ArchiveEvery: 1, ArchiveAt: "04:30", RateLimit: 300, MapStyle: defaultMapStyle}, warned: []string{MaxFileMBName}},
		{name: "no archive every kept reads 1", kept: map[string]string{MaxFileMBName: "20"}, want: Values{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 20, ArchiveEvery: 1, ArchiveAt: "03:00", RateLimit: 300, MapStyle: defaultMapStyle}},
		{name: "an archive every kept is read", kept: map[string]string{ArchiveEveryName: "7"}, want: Values{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 50, ArchiveEvery: 7, ArchiveAt: "03:00", RateLimit: 300, MapStyle: defaultMapStyle}},
		{name: "an archive every out of bounds", kept: map[string]string{ArchiveEveryName: "31"}, want: Default(), warned: []string{ArchiveEveryName}},
		{name: "an archive every of the wrong type", kept: map[string]string{ArchiveEveryName: `"7"`}, want: Default(), warned: []string{ArchiveEveryName}},
		{name: "a failing storage", storageErr: errStorage},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			storage := setupStorage(c.kept)
			storage.err = c.storageErr
			var logs bytes.Buffer
			k, err := Open(t.Context(), storage, slog.New(slog.NewTextHandler(&logs, nil)))
			if c.storageErr != nil {
				assert.ErrorIs(t, err, c.storageErr)
				assert.Nil(t, k)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.want, k.Current())
			assert.Equal(t, len(c.warned), strings.Count(logs.String(), "level=WARN"))
			for _, name := range c.warned {
				assert.Contains(t, logs.String(), "setting="+name)
			}
		})
	}
}

func Test_Keeper_Change(t *testing.T) {
	cases := []struct {
		name  string
		patch map[string]any
		want  Values
	}{
		{name: "a map style of an address with a port and a path", patch: map[string]any{MapStyleName: "https://a.test:8443/t/{z}/{x}/{y}.png"}, want: Values{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 50, ArchiveEvery: 1, ArchiveAt: "03:00", RateLimit: 300, MapStyle: "https://a.test:8443/t/{z}/{x}/{y}.png"}},
		{name: "a map style of none", patch: map[string]any{MapStyleName: ""}, want: Values{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 50, ArchiveEvery: 1, ArchiveAt: "03:00", RateLimit: 300}},
		{name: "a max file of 1", patch: map[string]any{MaxFileMBName: json.Number("1")}, want: Values{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 1, ArchiveEvery: 1, ArchiveAt: "03:00", RateLimit: 300, MapStyle: defaultMapStyle}},
		{name: "a max file of 10240", patch: map[string]any{MaxFileMBName: json.Number("10240")}, want: Values{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 10240, ArchiveEvery: 1, ArchiveAt: "03:00", RateLimit: 300, MapStyle: defaultMapStyle}},
		{name: "a rate limit of 0 for no limit", patch: map[string]any{RateLimitName: json.Number("0")}, want: Values{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 50, ArchiveEvery: 1, ArchiveAt: "03:00", RateLimit: 0, MapStyle: defaultMapStyle}},
		{name: "a rate limit of 60", patch: map[string]any{RateLimitName: json.Number("60")}, want: Values{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 50, ArchiveEvery: 1, ArchiveAt: "03:00", RateLimit: 60, MapStyle: defaultMapStyle}},
		{name: "a rate limit of 100000", patch: map[string]any{RateLimitName: json.Number("100000")}, want: Values{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 50, ArchiveEvery: 1, ArchiveAt: "03:00", RateLimit: 100000, MapStyle: defaultMapStyle}},
		{name: "an archive hour at midnight", patch: map[string]any{ArchiveAtName: "00:00"}, want: Values{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 50, ArchiveEvery: 1, ArchiveAt: "00:00", RateLimit: 300, MapStyle: defaultMapStyle}},
		{name: "an archive hour at 23:59", patch: map[string]any{ArchiveAtName: "23:59"}, want: Values{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 50, ArchiveEvery: 1, ArchiveAt: "23:59", RateLimit: 300, MapStyle: defaultMapStyle}},
		{name: "an archive every of 1", patch: map[string]any{ArchiveEveryName: json.Number("1")}, want: Values{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 50, ArchiveEvery: 1, ArchiveAt: "03:00", RateLimit: 300, MapStyle: defaultMapStyle}},
		{name: "an archive every of 30", patch: map[string]any{ArchiveEveryName: json.Number("30")}, want: Values{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 50, ArchiveEvery: 30, ArchiveAt: "03:00", RateLimit: 300, MapStyle: defaultMapStyle}},
		{name: "several settings at once", patch: map[string]any{MaxFileMBName: json.Number("20"), ArchiveAtName: "04:30", RateLimitName: json.Number("120")}, want: Values{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 20, ArchiveEvery: 1, ArchiveAt: "04:30", RateLimit: 120, MapStyle: defaultMapStyle}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			k := setupKeeper(t, setupStorage(nil))
			got, err := k.Change(t.Context(), c.patch)
			require.NoError(t, err)
			assert.Equal(t, c.want, got)
			assert.Equal(t, c.want, k.Current())
		})
	}
}

func Test_Keeper_Change_Storage(t *testing.T) {
	cases := []struct {
		name     string
		kept     map[string]string
		patch    map[string]any
		wantKept map[string]string
	}{
		{
			name:     "a map style off its default is kept as JSON",
			patch:    map[string]any{MapStyleName: "https://a.test"},
			wantKept: map[string]string{MapStyleName: `"https://a.test"`},
		},
		{
			name:     "no map style is kept as an empty JSON string",
			patch:    map[string]any{MapStyleName: ""},
			wantKept: map[string]string{MapStyleName: `""`},
		},
		{
			name:     "a map style back to its default is forgotten",
			kept:     map[string]string{MapStyleName: `"https://a.test"`},
			patch:    map[string]any{MapStyleName: defaultMapStyle},
			wantKept: map[string]string{},
		},
		{
			name:     "a setting off its default is kept as JSON",
			patch:    map[string]any{MaxFileMBName: json.Number("20"), ArchiveAtName: "04:30", RateLimitName: json.Number("0")},
			wantKept: map[string]string{MaxFileMBName: "20", ArchiveAtName: `"04:30"`, RateLimitName: "0"},
		},
		{
			name:     "a setting back to its default is forgotten",
			kept:     map[string]string{MaxFileMBName: "20"},
			patch:    map[string]any{MaxFileMBName: json.Number("50")},
			wantKept: map[string]string{},
		},
		{
			name:     "a setting not named is kept as it was",
			kept:     map[string]string{RateLimitName: "0"},
			patch:    map[string]any{MaxFileMBName: json.Number("20")},
			wantKept: map[string]string{RateLimitName: "0", MaxFileMBName: "20"},
		},
		{
			name:     "an archive every off its default is kept as JSON",
			patch:    map[string]any{ArchiveEveryName: json.Number("7")},
			wantKept: map[string]string{ArchiveEveryName: "7"},
		},
		{
			name:     "an archive every back to 1 is forgotten",
			kept:     map[string]string{ArchiveEveryName: "7"},
			patch:    map[string]any{ArchiveEveryName: json.Number("1")},
			wantKept: map[string]string{},
		},
		{
			name:     "a setting back to its default beside one changed",
			kept:     map[string]string{MaxFileMBName: "20"},
			patch:    map[string]any{MaxFileMBName: json.Number("50"), ArchiveAtName: "04:30"},
			wantKept: map[string]string{ArchiveAtName: `"04:30"`},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			storage := setupStorage(c.kept)
			k := setupKeeper(t, storage)
			_, err := k.Change(t.Context(), c.patch)
			require.NoError(t, err)
			assert.Equal(t, c.wantKept, storage.kept)
		})
	}
}

func Test_Keeper_Change_Refused(t *testing.T) {
	cases := []struct {
		name  string
		patch map[string]any
		want  []schema.Problem
	}{
		{name: "a max file of 0", patch: map[string]any{MaxFileMBName: json.Number("0")},
			want: []schema.Problem{problem(MaxFileMBName, schema.CodeMin, map[string]any{"min": int64(1)})}},
		{name: "a max file of 10241", patch: map[string]any{MaxFileMBName: json.Number("10241")},
			want: []schema.Problem{problem(MaxFileMBName, schema.CodeMax, map[string]any{"max": int64(10240)})}},
		{name: "a max file as a string", patch: map[string]any{MaxFileMBName: "20"},
			want: []schema.Problem{problem(MaxFileMBName, schema.CodeType, map[string]any{"type": string(schema.Integer)})}},
		{name: "a max file of 1.5", patch: map[string]any{MaxFileMBName: json.Number("1.5")},
			want: []schema.Problem{problem(MaxFileMBName, schema.CodeType, map[string]any{"type": string(schema.Integer)})}},
		{name: "a max file null", patch: map[string]any{MaxFileMBName: nil},
			want: []schema.Problem{problem(MaxFileMBName, schema.CodeType, map[string]any{"type": string(schema.Integer)})}},
		{name: "a rate limit of 59", patch: map[string]any{RateLimitName: json.Number("59")},
			want: []schema.Problem{problem(RateLimitName, schema.CodeMin, map[string]any{"min": int64(60)})}},
		{name: "a rate limit of -1", patch: map[string]any{RateLimitName: json.Number("-1")},
			want: []schema.Problem{problem(RateLimitName, schema.CodeMin, map[string]any{"min": int64(60)})}},
		{name: "a rate limit of 100001", patch: map[string]any{RateLimitName: json.Number("100001")},
			want: []schema.Problem{problem(RateLimitName, schema.CodeMax, map[string]any{"max": int64(100000)})}},
		{name: "a rate limit beyond int64", patch: map[string]any{RateLimitName: json.Number("9223372036854775808")},
			want: []schema.Problem{problem(RateLimitName, schema.CodeMax, map[string]any{"max": int64(100000)})}},
		{name: "an hour of 24:00", patch: map[string]any{ArchiveAtName: "24:00"},
			want: []schema.Problem{problem(ArchiveAtName, schema.CodePattern, map[string]any{"pattern": hourPattern})}},
		{name: "an hour of one digit", patch: map[string]any{ArchiveAtName: "3:00"},
			want: []schema.Problem{problem(ArchiveAtName, schema.CodePattern, map[string]any{"pattern": hourPattern})}},
		{name: "an hour of 03:60", patch: map[string]any{ArchiveAtName: "03:60"},
			want: []schema.Problem{problem(ArchiveAtName, schema.CodePattern, map[string]any{"pattern": hourPattern})}},
		{name: "an empty hour", patch: map[string]any{ArchiveAtName: ""},
			want: []schema.Problem{problem(ArchiveAtName, schema.CodePattern, map[string]any{"pattern": hourPattern})}},
		{name: "an hour as a number", patch: map[string]any{ArchiveAtName: json.Number("3")},
			want: []schema.Problem{problem(ArchiveAtName, schema.CodeType, map[string]any{"type": "string"})}},
		{name: "an archive every of 0", patch: map[string]any{ArchiveEveryName: json.Number("0")},
			want: []schema.Problem{problem(ArchiveEveryName, schema.CodeMin, map[string]any{"min": int64(1)})}},
		{name: "an archive every of 31", patch: map[string]any{ArchiveEveryName: json.Number("31")},
			want: []schema.Problem{problem(ArchiveEveryName, schema.CodeMax, map[string]any{"max": int64(30)})}},
		{name: "an archive every as a string", patch: map[string]any{ArchiveEveryName: "7"},
			want: []schema.Problem{problem(ArchiveEveryName, schema.CodeType, map[string]any{"type": string(schema.Integer)})}},
		{name: "an archive every of 1.5", patch: map[string]any{ArchiveEveryName: json.Number("1.5")},
			want: []schema.Problem{problem(ArchiveEveryName, schema.CodeType, map[string]any{"type": string(schema.Integer)})}},
		{name: "a map style of http", patch: map[string]any{MapStyleName: "http://a.test"},
			want: []schema.Problem{problem(MapStyleName, schema.CodePattern, map[string]any{"pattern": mapStylePattern})}},
		{name: "a map style of a path", patch: map[string]any{MapStyleName: "/a"},
			want: []schema.Problem{problem(MapStyleName, schema.CodePattern, map[string]any{"pattern": mapStylePattern})}},
		{name: "a map style with no host", patch: map[string]any{MapStyleName: "https://"},
			want: []schema.Problem{problem(MapStyleName, schema.CodePattern, map[string]any{"pattern": mapStylePattern})}},
		{name: "a map style with a user", patch: map[string]any{MapStyleName: "https://u:p@a.test"},
			want: []schema.Problem{problem(MapStyleName, schema.CodePattern, map[string]any{"pattern": mapStylePattern})}},
		{name: "a map style of more than 2000 characters", patch: map[string]any{MapStyleName: "https://a.test/" + strings.Repeat("a", 2000)},
			want: []schema.Problem{problem(MapStyleName, schema.CodePattern, map[string]any{"pattern": mapStylePattern})}},
		{name: "a map style with a semicolon", patch: map[string]any{MapStyleName: "https://a;b"},
			want: []schema.Problem{problem(MapStyleName, schema.CodePattern, map[string]any{"pattern": mapStylePattern})}},
		{name: "a map style with a space", patch: map[string]any{MapStyleName: "https://a b"},
			want: []schema.Problem{problem(MapStyleName, schema.CodePattern, map[string]any{"pattern": mapStylePattern})}},
		{name: "a map style with a wildcard host", patch: map[string]any{MapStyleName: "https://*.a.test"},
			want: []schema.Problem{problem(MapStyleName, schema.CodePattern, map[string]any{"pattern": mapStylePattern})}},
		{name: "a map style with an IPv6 host", patch: map[string]any{MapStyleName: "https://[::1]"},
			want: []schema.Problem{problem(MapStyleName, schema.CodePattern, map[string]any{"pattern": mapStylePattern})}},
		{name: "a map style as a number", patch: map[string]any{MapStyleName: json.Number("1")},
			want: []schema.Problem{problem(MapStyleName, schema.CodeType, map[string]any{"type": "string"})}},
		{name: "an unknown setting", patch: map[string]any{"gone": json.Number("1")},
			want: []schema.Problem{problem("gone", schema.CodeUnknown, nil)}},
		{name: "several bad settings give several problems", patch: map[string]any{MaxFileMBName: json.Number("0"), RateLimitName: json.Number("59")},
			want: []schema.Problem{
				problem(MaxFileMBName, schema.CodeMin, map[string]any{"min": int64(1)}),
				problem(RateLimitName, schema.CodeMin, map[string]any{"min": int64(60)}),
			}},
		{name: "a good setting beside a bad one", patch: map[string]any{MaxFileMBName: json.Number("20"), ArchiveAtName: "25:00"},
			want: []schema.Problem{problem(ArchiveAtName, schema.CodePattern, map[string]any{"pattern": hourPattern})}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			storage := setupStorage(nil)
			k := setupKeeper(t, storage)
			watched := 0
			k.Watch(func(Values) { watched++ })

			_, err := k.Change(t.Context(), c.patch)
			var invalid *store.InvalidError
			require.ErrorAs(t, err, &invalid)
			assert.Equal(t, c.want, invalid.Problems)
			assert.Equal(t, Default(), k.Current())
			assert.Empty(t, storage.kept)
			assert.Zero(t, storage.writes)
			assert.Zero(t, watched)
		})
	}
}

func Test_Keeper_Change_NoEffect(t *testing.T) {
	cases := []struct {
		name       string
		storageErr error
		patch      map[string]any
		wantWrites int
		wantErr    error
	}{
		{name: "the value already in place", patch: map[string]any{MaxFileMBName: json.Number("50")}},
		{name: "a storage failure", storageErr: errStorage, patch: map[string]any{MaxFileMBName: json.Number("20")}, wantWrites: 1, wantErr: errStorage},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			storage := setupStorage(nil)
			k := setupKeeper(t, storage)
			storage.err = c.storageErr
			watched := 0
			k.Watch(func(Values) { watched++ })

			_, err := k.Change(t.Context(), c.patch)
			assert.ErrorIs(t, err, c.wantErr)
			assert.Equal(t, c.wantWrites, storage.writes)
			assert.Equal(t, Default(), k.Current())
			assert.Zero(t, watched)
		})
	}
}

func Test_Keeper_Change_Canceled(t *testing.T) {
	storage := setupStorage(nil)
	k := setupKeeper(t, storage)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	got, err := k.Change(ctx, map[string]any{MaxFileMBName: json.Number("20")})
	require.NoError(t, err)
	assert.Equal(t, 20, got.MaxFileMB)
	assert.NoError(t, storage.ctxErr)
	assert.Equal(t, "20", storage.kept[MaxFileMBName])
}

func Test_Keeper_Watch(t *testing.T) {
	k := setupKeeper(t, setupStorage(nil))
	var applied []Values
	k.Watch(func(v Values) { applied = append(applied, v) })

	_, err := k.Change(t.Context(), map[string]any{MaxFileMBName: json.Number("20")})
	require.NoError(t, err)
	_, err = k.Change(t.Context(), map[string]any{MaxFileMBName: json.Number("20")})
	require.NoError(t, err)
	_, err = k.Change(t.Context(), map[string]any{RateLimitName: json.Number("0")})
	require.NoError(t, err)

	assert.Equal(t, []Values{
		{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 20, ArchiveEvery: 1, ArchiveAt: "03:00", RateLimit: 300, MapStyle: defaultMapStyle},
		{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 20, ArchiveEvery: 1, ArchiveAt: "03:00", RateLimit: 0, MapStyle: defaultMapStyle},
	}, applied)
}

func Test_Keeper_Concurrent(t *testing.T) {
	storage := setupStorage(nil)
	k := setupKeeper(t, storage)
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			_, err := k.Change(t.Context(), map[string]any{MaxFileMBName: json.Number(strconv.Itoa(i + 1))})
			assert.NoError(t, err)
		})
	}
	for range 20 {
		wg.Go(func() {
			_ = k.Current()
		})
	}
	wg.Wait()

	reopened := setupKeeper(t, storage)
	assert.Equal(t, k.Current(), reopened.Current())
}
