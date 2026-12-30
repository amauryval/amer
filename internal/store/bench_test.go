package store

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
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

func Benchmark_Store_Box(b *testing.B) {
	const records, group = 1000000, 10000
	s := setupBoxStore(b, setupGeometry("area", "point", 4326))
	for start := 0; start < records; start += group {
		setupWrite(b, s, func(tx *Tx) error {
			for i := start; i < start+group; i++ {
				point := fmt.Sprintf(`{"type":"Point","coordinates":[%d,%d]}`, i%1000, i/1000)
				if _, err := tx.Create("items", Record{"area": json.RawMessage(point)}); err != nil {
					return err
				}
			}
			return nil
		})
	}
	who := rules.Who{Administrator: true}
	for _, c := range []struct{ name, box string }{
		{name: "rectangle of 2000", box: "100,100,149,139"},
		{name: "rectangle of all", box: "0,0,999,999"},
	} {
		params := url.Values{"filter[area][bbox]": {c.box}, "limit": {"2000"}}
		view, _ := rules.Read(s.catalog.Load().schema, "items", who)
		query, problems := view.List(params)
		require.Empty(b, problems)
		explained, err := s.Query(context.Background(), "EXPLAIN QUERY PLAN "+query.SQL, query.Args...)
		require.NoError(b, err)
		for explained.Next() {
			var id, parent, unused int
			var detail string
			require.NoError(b, explained.Scan(&id, &parent, &unused, &detail))
			b.Log(c.name, ": ", detail)
		}
		require.NoError(b, explained.Close())
		b.Run(c.name, func(b *testing.B) {
			for b.Loop() {
				page, err := s.List(context.Background(), "items", who, params)
				if err != nil || len(page.Items) != 2000 {
					b.Fatal(len(page.Items), err)
				}
			}
		})
	}
	b.Run("building", func(b *testing.B) {
		ctx := context.Background()
		for b.Loop() {
			b.StopTimer()
			current := s.catalog.Load().schema
			require.NoError(b, execAll(ctx, s.writer, "BEGIN IMMEDIATE"))
			_, err := dropBoxTriggers(ctx, s.writer, "")
			require.NoError(b, err)
			require.NoError(b, execAll(ctx, s.writer, "DROP TABLE "+quote(schema.BoxTable("items", "area"))))
			b.StartTimer()
			require.NoError(b, syncBoxes(ctx, s.writer, current))
			require.NoError(b, s.guard.commit(ctx, s.writer))
		}
	})
}

func Benchmark_Store_BoxWrite(b *testing.B) {
	for _, c := range []struct {
		name, field string
		values      Record
	}{
		{name: "without geometry", field: `{"name":"title","type":"text"}`, values: Record{"title": "short"}},
		{name: "with geometry", field: setupGeometry("area", "point", 4326),
			values: Record{"area": json.RawMessage(`{"type":"Point","coordinates":[2.35,48.85]}`)}},
	} {
		b.Run(c.name, func(b *testing.B) {
			s := setupBoxStore(b, c.field)
			for b.Loop() {
				setupWrite(b, s, func(tx *Tx) error {
					_, err := tx.Create("items", c.values)
					return err
				})
			}
		})
	}
}

func setupBoxStore(b *testing.B, field string) *Store {
	options := setupChangeOptions(b)
	options.Dir = setupBenchDir(b)
	s := setupStore(b, options)
	setupApply(b, s, "items", field)
	return s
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
