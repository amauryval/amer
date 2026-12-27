package store

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/amauryval/amer/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	changeKillDirEnv   = "AMER_CHANGE_KILL_DIR"
	changeKillRounds   = 3
	changeKillVersions = 20
	changeKillRecords  = 3
)

func setupKillOptions(base string) Options {
	opts := setupOptions(filepath.Join(base, "data"))
	opts.MigrationsDir = filepath.Join(base, "migrations")
	return opts
}

func setupKillChange(tb testing.TB, s *Store, op int) SchemaChange {
	tb.Helper()
	return setupMutated(tb, s, "items", func(d *schema.Definition) {
		switch op {
		case 0:
			next := schema.Decimal
			if typeOf(d, "n") == schema.Decimal {
				next = schema.Integer
			}
			setupRetype(d, "n", next)
		case 1:
			if !slices.ContainsFunc(d.Fields, func(f schema.FieldDefinition) bool { return f.Name == "extra" }) {
				d.Fields = append(d.Fields, schema.FieldDefinition{Name: "extra", Type: schema.Text})
			}
		case 2:
			d.Fields = slices.DeleteFunc(d.Fields, func(f schema.FieldDefinition) bool { return f.Name == "extra" })
		}
	})
}

func typeOf(d *schema.Definition, name string) schema.Type {
	for _, f := range d.Fields {
		if f.Name == name {
			return f.Type
		}
	}
	return ""
}

func Test_ChangeWriter(t *testing.T) {
	base := os.Getenv(changeKillDirEnv)
	if base == "" {
		t.Skip("run by Test_Store_Change_KillKeepsConfirmed")
	}
	s := setupStore(t, setupKillOptions(base))
	if setupVersion(t, s) == 0 {
		setupApply(t, s, "items", fieldTitle, fieldNumber)
	}
	for step := 0; ; step++ {
		version, err := s.Change(context.Background(), setupKillChange(t, s, step%3))
		if err != nil {
			fmt.Printf("error %v\n", err)
			return
		}
		fmt.Printf("version %d\n", version)
		for k := range changeKillRecords {
			record, err := setupWriteRecord(s, fmt.Sprintf("w%d-%d", step, k))
			if err != nil {
				fmt.Printf("error %v\n", err)
				return
			}
			fmt.Printf("record %s\n", record)
		}
	}
}

func setupWriteRecord(s *Store, title string) (string, error) {
	var id string
	err := s.Write(context.Background(), func(tx *Tx) error {
		record, err := tx.Create("items", Record{"title": title})
		if err != nil {
			return err
		}
		id = record[columnID].(string)
		return nil
	})
	return id, err
}

func runKillChanger(t *testing.T, base string) (int, []string) {
	t.Helper()
	exe, err := os.Executable()
	require.NoError(t, err)
	cmd := exec.Command(exe, "-test.run=^Test_ChangeWriter$")
	cmd.Env = append(os.Environ(), changeKillDirEnv+"="+base)
	stdout, err := cmd.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())

	reader := bufio.NewScanner(stdout)
	last, versions, failure := 0, 0, ""
	var ids []string
	killed := false
	for reader.Scan() {
		line := reader.Text()
		switch {
		case strings.HasPrefix(line, "version "):
			last, _ = strconv.Atoi(strings.TrimPrefix(line, "version "))
			versions++
		case strings.HasPrefix(line, "record "):
			ids = append(ids, strings.TrimPrefix(line, "record "))
		case strings.HasPrefix(line, "error "):
			failure = line
		}
		if !killed && versions >= changeKillVersions {
			require.NoError(t, cmd.Process.Kill())
			killed = true
		}
		if failure != "" {
			break
		}
	}
	_ = cmd.Wait()
	require.Empty(t, failure)
	require.GreaterOrEqual(t, versions, changeKillVersions)
	return last, ids
}

func Test_Store_Change_KillKeepsConfirmed(t *testing.T) {
	base := t.TempDir()
	var confirmed []string
	last := 0
	for range changeKillRounds {
		version, ids := runKillChanger(t, base)
		confirmed = append(confirmed, ids...)
		last = max(last, version)

		s := setupStore(t, setupKillOptions(base))
		assert.GreaterOrEqual(t, setupVersion(t, s), last)
		stored := setupIDs(t, s, "SELECT id FROM items")
		for _, id := range confirmed {
			assert.True(t, stored[id], id)
		}
		assert.Equal(t, "ok", setupIntegrity(t, s))
		require.NoError(t, s.Close())
	}
}
