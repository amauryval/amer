package store

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

func Benchmark_Store_Write(b *testing.B) {
	for _, clients := range []int{1, 16, 100} {
		b.Run(fmt.Sprintf("clients=%d", clients), func(b *testing.B) {
			s := setupStore(b, setupOptions(setupBenchDir(b), setupItemsSeries()))
			body := strings.Repeat("x", 500)
			var next atomic.Int64
			var wg sync.WaitGroup
			b.ResetTimer()
			for range clients {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for next.Add(1) <= int64(b.N) {
						err := s.Write(context.Background(), func(tx *Tx) error {
							_, err := tx.Create("items", Record{"title": "short", "body": body})
							return err
						})
						if err != nil {
							b.Error(err)
							return
						}
					}
				}()
			}
			wg.Wait()
			b.StopTimer()
			status, err := s.Status(context.Background())
			require.NoError(b, err)
			b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "writes/s")
			b.ReportMetric(status.MeanGroupSize, "group-size")
		})
	}
}

func Benchmark_Store_Read(b *testing.B) {
	s := setupStore(b, setupOptions(setupBenchDir(b), setupItemsSeries()))
	ids := make([]string, 10000)
	setupWrite(b, s, func(tx *Tx) error {
		for i := range ids {
			record, err := tx.Create("items", Record{"title": "short"})
			if err != nil {
				return err
			}
			ids[i] = record[columnID].(string)
		}
		return nil
	})
	target := ids[len(ids)/2]
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			rows, err := s.Query(context.Background(), "SELECT title FROM items WHERE id = ?", target)
			if err != nil {
				b.Error(err)
				return
			}
			found := rows.Next()
			_ = rows.Close()
			if !found {
				b.Error("record not found")
				return
			}
		}
	})
}

func setupBenchDir(b *testing.B) string {
	root := os.Getenv("AMER_BENCH_DIR")
	if root == "" {
		return b.TempDir()
	}
	dir, err := os.MkdirTemp(root, "amer-bench-")
	require.NoError(b, err)
	b.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}
