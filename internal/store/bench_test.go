package store

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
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

func Benchmark_Store_List(b *testing.B) {
	const records, group = 100000, 1000
	s := setupStore(b, setupOptions(setupBenchDir(b), setupSeries(setupTable("items", "title TEXT NOT NULL", "n INTEGER"),
		"CREATE INDEX items_n ON items(n)")))
	for start := 0; start < records; start += group {
		setupWrite(b, s, func(tx *Tx) error {
			for i := start; i < start+group; i++ {
				if _, err := tx.Create("items", Record{"title": "short", "n": i}); err != nil {
					return err
				}
			}
			return nil
		})
	}
	far := url.Values{"sort": {"n"}, "limit": {"200"}}
	for range records * 9 / 10 / 200 {
		page, err := s.List(context.Background(), "items", rules.Who{Administrator: true}, far)
		require.NoError(b, err)
		far.Set("cursor", *page.Next)
	}
	for _, c := range []struct {
		name   string
		params url.Values
	}{
		{name: "first page", params: url.Values{}},
		{name: "sorted, far page", params: far},
	} {
		b.Run(c.name, func(b *testing.B) {
			for b.Loop() {
				if _, err := s.List(context.Background(), "items", rules.Who{Administrator: true}, c.params); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func Benchmark_Store_Search(b *testing.B) {
	const records = 10000
	s := setupStore(b, setupOptions(setupBenchDir(b), setupSeries(setupTable("items", "title TEXT NOT NULL", "body TEXT"))))
	body := strings.Repeat("x", 2000)
	setupWrite(b, s, func(tx *Tx) error {
		for range records {
			if _, err := tx.Create("items", Record{"title": "short", "body": body}); err != nil {
				return err
			}
		}
		return nil
	})
	params := url.Values{"search": {"absent"}, "limit": {"50"}}
	b.ResetTimer()
	for b.Loop() {
		if _, err := s.List(context.Background(), "items", rules.Who{Administrator: true}, params); err != nil {
			b.Fatal(err)
		}
	}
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
