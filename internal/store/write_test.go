package store

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testUUIDv7 = "018f0a2e-7c3b-7d4e-8f5a-1b2c3d4e5f60"
	testAbsent = "018f0a2e-7c3b-7d4e-8f5a-1b2c3d4e5f61"
)

var (
	uuidV7  = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	instant = regexp.MustCompile(`^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d\.\d{3}Z$`)
)

func Test_Tx_Create(t *testing.T) {
	cases := []struct {
		name    string
		values  Record
		wantErr string
		want    error
	}{
		{name: "an absent id is made", values: Record{"title": "a"}},
		{name: "a version 7 id is kept", values: Record{"title": "a", "id": testUUIDv7}},
		{name: "an uppercase id is refused", values: Record{"title": "a", "id": strings.ToUpper(testUUIDv7)}, wantErr: "id: type", want: ErrConstraint},
		{name: "a version 4 id is refused", values: Record{"title": "a", "id": "018f0a2e-7c3b-4d4e-8f5a-1b2c3d4e5f60"}, wantErr: "id: type", want: ErrConstraint},
		{name: "an empty id is refused", values: Record{"title": "a", "id": ""}, wantErr: "id: type", want: ErrConstraint},
		{name: "a nil id is refused", values: Record{"title": "a", "id": nil}, wantErr: "id: type", want: ErrConstraint},
		{name: "a numeric id is refused", values: Record{"title": "a", "id": 7}, wantErr: "id: type", want: ErrConstraint},
		{name: "an id already used is refused", values: Record{"title": "a", "id": testUUIDv7}, wantErr: "id: unique", want: ErrConstraint},
		{name: "a created_at is set by the engine", values: Record{"title": "a", "created_at": "x"}, wantErr: "created_at: read_only", want: ErrConstraint},
		{name: "an updated_at is set by the engine", values: Record{"title": "a", "updated_at": "x"}, wantErr: "updated_at: read_only", want: ErrConstraint},
		{name: "a _version is set by the engine", values: Record{"title": "a", "_version": 9}, wantErr: "_version: read_only", want: ErrConstraint},
		{name: "a _rowid is set by the engine", values: Record{"title": "a", "_rowid": 9}, wantErr: "_rowid: read_only", want: ErrConstraint},
		{name: "an unknown column is refused", values: Record{"title": "a", "nope": 1}, wantErr: "nope: unknown", want: ErrConstraint},
		{name: "a struct value is refused", values: Record{"title": "a", "payload": struct{}{}}, wantErr: "payload: type", want: ErrConstraint},
	}
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := s.Write(context.Background(), func(tx *Tx) error {
				_, err := tx.Create("items", c.values)
				return err
			})
			if c.wantErr == "" {
				require.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, c.wantErr)
			if c.want != nil {
				assert.ErrorIs(t, err, c.want)
			}
		})
	}
}

func Test_Tx_Create_Record(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	stored := setupCreate(t, s, "items", Record{"title": "a"})
	assert.Regexp(t, uuidV7, stored["id"])
	assert.Equal(t, int64(1), stored["_version"])
	assert.Equal(t, stored["created_at"], stored["updated_at"])
	assert.Regexp(t, instant, stored["created_at"])
	assert.Len(t, stored, 9)
	assert.NotContains(t, stored, "_rowid")

	kept := setupCreate(t, s, "items", Record{"title": "b", "id": testUUIDv7})
	assert.Equal(t, testUUIDv7, kept["id"])
}

func Test_Tx_Values(t *testing.T) {
	cases := []struct {
		name  string
		value any
		want  any
	}{
		{name: "nil", value: nil, want: nil},
		{name: "a true bool", value: true, want: int64(1)},
		{name: "a false bool", value: false, want: int64(0)},
		{name: "an int", value: 7, want: int64(7)},
		{name: "an int64", value: int64(8), want: int64(8)},
		{name: "a float", value: 1.5, want: 1.5},
		{name: "a string", value: "text", want: "text"},
		{name: "a blob", value: []byte("blob"), want: []byte("blob")},
		{name: "a time in another zone", value: time.Date(2026, 1, 2, 3, 4, 5, 600_000_000, time.FixedZone("plus-one", 3600)), want: "2026-01-02T02:04:05.600Z"},
	}
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stored := setupCreate(t, s, "items", Record{"title": "a", "payload": c.value})
			assert.Equal(t, c.want, stored["payload"])
		})
	}
}

func Test_Tx_Get(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	created := setupCreate(t, s, "items", Record{"title": "a", "body": "b"})
	assert.Equal(t, created, setupGet(t, s, "items", created["id"].(string)))
}

func Test_Tx_Update(t *testing.T) {
	cases := []struct {
		name        string
		base        int64
		conflict    bool
		wantVersion int64
		wantTitle   string
	}{
		{name: "base 0 checks nothing", base: 0, wantVersion: 2, wantTitle: "c"},
		{name: "the current version passes", base: 1, wantVersion: 2, wantTitle: "c"},
		{name: "another version conflicts", base: 5, conflict: true, wantVersion: 1, wantTitle: "a"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
			created := setupCreate(t, s, "items", Record{"title": "a", "body": "b"})
			id := created["id"].(string)
			err := s.Write(context.Background(), func(tx *Tx) error {
				_, err := tx.Update("items", id, c.base, Record{"title": "c"})
				return err
			})
			if c.conflict {
				var conflict *ConflictError
				require.ErrorAs(t, err, &conflict)
				assert.Equal(t, int64(1), conflict.Current[columnVersion])
			} else {
				require.NoError(t, err)
			}
			stored := setupGet(t, s, "items", id)
			assert.Equal(t, c.wantVersion, stored["_version"])
			assert.Equal(t, c.wantTitle, stored["title"])
			assert.Equal(t, "b", stored["body"])
			assert.Equal(t, created["created_at"], stored["created_at"])
		})
	}
}

func Test_Tx_Update_Refused(t *testing.T) {
	cases := []struct {
		name    string
		values  Record
		wantErr string
	}{
		{name: "an id", values: Record{"id": testAbsent}, wantErr: "id: read_only"},
		{name: "a created_at", values: Record{"created_at": "x"}, wantErr: "created_at: read_only"},
		{name: "an updated_at", values: Record{"updated_at": "x"}, wantErr: "updated_at: read_only"},
		{name: "a _version", values: Record{"_version": 9}, wantErr: "_version: read_only"},
		{name: "a _rowid", values: Record{"_rowid": 3}, wantErr: "_rowid: read_only"},
	}
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	id := setupCreate(t, s, "items", Record{"title": "a"})["id"].(string)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := s.Write(context.Background(), func(tx *Tx) error {
				_, err := tx.Update("items", id, 0, c.values)
				return err
			})
			assert.ErrorContains(t, err, c.wantErr)
		})
	}
}

func Test_Tx_Delete(t *testing.T) {
	cases := []struct {
		name     string
		base     int64
		conflict bool
		wantRows int
	}{
		{name: "base 0 deletes", base: 0, wantRows: 0},
		{name: "the current version deletes", base: 1, wantRows: 0},
		{name: "another version conflicts", base: 5, conflict: true, wantRows: 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
			id := setupCreate(t, s, "items", Record{"title": "a"})["id"].(string)
			err := s.Write(context.Background(), func(tx *Tx) error {
				return tx.Delete("items", id, c.base)
			})
			if c.conflict {
				var conflict *ConflictError
				require.ErrorAs(t, err, &conflict)
				assert.Equal(t, int64(1), conflict.Current[columnVersion])
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, c.wantRows, setupCount(t, s, "SELECT count(*) FROM items"))
		})
	}
}

func Test_Tx_Errors(t *testing.T) {
	s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
	cases := []struct {
		name string
		run  func(*Tx) error
		want error
	}{
		{name: "Get of an absent id", run: func(tx *Tx) error { _, err := tx.Get("items", testAbsent); return err }, want: ErrNotFound},
		{name: "Update of an absent id", run: func(tx *Tx) error {
			_, err := tx.Update("items", testAbsent, 0, Record{"title": "a"})
			return err
		}, want: ErrNotFound},
		{name: "Delete of an absent id", run: func(tx *Tx) error { return tx.Delete("items", testAbsent, 0) }, want: ErrNotFound},
		{name: "an absent table", run: func(tx *Tx) error { _, err := tx.Create("missing", Record{}); return err }, want: ErrUnknownTable},
		{name: "a system table", run: func(tx *Tx) error { _, err := tx.Get("_meta", testAbsent); return err }, want: ErrUnknownTable},
		{name: "an unknown column", run: func(tx *Tx) error {
			_, err := tx.Create("items", Record{"title": "a", `title" --`: "x"})
			return err
		}, want: ErrConstraint},
		{name: "a duplicate unique value", run: func(tx *Tx) error {
			if _, err := tx.Create("items", Record{"title": "a", "code": "x"}); err != nil {
				return err
			}
			_, err := tx.Create("items", Record{"title": "b", "code": "x"})
			return err
		}, want: ErrConstraint},
		{name: "a missing NOT NULL value", run: func(tx *Tx) error { _, err := tx.Create("items", Record{"body": "b"}); return err }, want: ErrConstraint},
		{name: "an immediate foreign key pointing at nothing", run: func(tx *Tx) error {
			_, err := tx.Create("items", Record{"title": "a", "parent_id": testAbsent})
			return err
		}, want: ErrConstraint},
		{name: "a deferred foreign key pointing at nothing", run: func(tx *Tx) error {
			_, err := tx.Create("links", Record{"parent_id": testAbsent})
			return err
		}, want: ErrConstraint},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.ErrorIs(t, s.Write(context.Background(), c.run), c.want)
		})
	}
}

func Test_Store_Write(t *testing.T) {
	cases := []struct {
		name string
		fail bool
		want int
	}{
		{name: "all writes kept when the function succeeds", want: 2},
		{name: "all writes undone when the function fails", fail: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupOptions(t.TempDir(), setupItemsSeries()))
			err := s.Write(context.Background(), func(tx *Tx) error {
				first, err := tx.Create("items", Record{"title": "a"})
				if err != nil {
					return err
				}
				got, err := tx.Get("items", first["id"].(string))
				if err != nil {
					return err
				}
				if got["title"] != "a" {
					return errors.New("the write is not seen")
				}
				if _, err := tx.Create("items", Record{"title": "b"}); err != nil {
					return err
				}
				if c.fail {
					return errors.New("stop")
				}
				return nil
			})
			if c.fail {
				assert.ErrorContains(t, err, "stop")
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, c.want, setupCount(t, s, "SELECT count(*) FROM items"))
		})
	}
}
