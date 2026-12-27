package store

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	crashDirEnv    = "AMER_CRASH_DIR"
	crashWriters   = 20
	crashMinWrites = 500
	crashRounds    = 3
)

func Test_CrashWriter(t *testing.T) {
	dir := os.Getenv(crashDirEnv)
	if dir == "" {
		t.Skip("run by Test_Store_KillKeepsConfirmedWrites")
	}
	s, err := Open(context.Background(), setupOptions(dir, setupItemsSeries()))
	require.NoError(t, err)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for range crashWriters {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				var id string
				err := s.Write(context.Background(), func(tx *Tx) error {
					record, err := tx.Create("items", Record{"title": "crash"})
					if err != nil {
						return err
					}
					id = record[columnID].(string)
					return nil
				})
				if err != nil {
					return
				}
				mu.Lock()
				_, _ = os.Stdout.Write([]byte(id + "\n"))
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
}

func Test_Store_KillKeepsConfirmedWrites(t *testing.T) {
	dir := t.TempDir()
	var confirmed []string
	for range crashRounds {
		confirmed = append(confirmed, runCrashWriter(t, dir, crashMinWrites)...)
		s := setupStore(t, setupOptions(dir, setupItemsSeries()))
		stored := setupIDs(t, s, "SELECT id FROM items")
		var missing []string
		for _, id := range confirmed {
			if !stored[id] {
				missing = append(missing, id)
			}
		}
		assert.Empty(t, missing)
		assert.Equal(t, "ok", setupIntegrity(t, s))
		require.NoError(t, s.Close())
	}
}

func runCrashWriter(t *testing.T, dir string, want int) []string {
	t.Helper()
	exe, err := os.Executable()
	require.NoError(t, err)
	cmd := exec.Command(exe, "-test.run=^Test_CrashWriter$")
	cmd.Env = append(os.Environ(), crashDirEnv+"="+dir)
	stdout, err := cmd.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())

	reader := bufio.NewReader(stdout)
	var ids []string
	for len(ids) < want {
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		ids = append(ids, line[:len(line)-1])
	}
	require.NoError(t, cmd.Process.Kill())
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		ids = append(ids, line[:len(line)-1])
	}
	_ = cmd.Wait()
	require.GreaterOrEqual(t, len(ids), want)
	return ids
}

func setupIntegrity(tb testing.TB, s *Store) string {
	tb.Helper()
	rows, err := s.Query(context.Background(), "PRAGMA integrity_check")
	require.NoError(tb, err)
	defer func() { _ = rows.Close() }()
	require.True(tb, rows.Next())
	var result string
	require.NoError(tb, rows.Scan(&result))
	return result
}
