package store

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"slices"

	"github.com/amauryval/amer/internal/schema"
)

var randomKinds = []schema.Type{schema.Text, schema.Integer, schema.Decimal, schema.Boolean, schema.Date,
	schema.Instant, schema.JSON, schema.Relation, schema.Relations}

func randomValue(r *rand.Rand, typ schema.Type, ids []string) any {
	switch typ {
	case schema.Text:
		return []any{"12", "x", "007", "3.5", "true", "2026-01-02", "2026-01-02T10:00:00Z", "", " 5", "1e3",
			"it's */ \"q\"", "null", "9223372036854775808", "-0", "0", "é"}[r.Intn(16)]
	case schema.Integer:
		return []any{int64(0), int64(1), int64(-5), int64(9007199254740993), int64(9223372036854775807), int64(42)}[r.Intn(6)]
	case schema.Decimal:
		return []any{0.0, 1.0, 3.5, 0.1, 1e300, -2.0, 1e18, 9.3e18}[r.Intn(8)]
	case schema.Boolean:
		return r.Intn(2) == 0
	case schema.Date:
		return []any{"2026-01-31", "0001-01-01", "2024-02-29"}[r.Intn(3)]
	case schema.Instant:
		return []any{"2026-01-31T00:00:00Z", "2026-01-31T10:11:12.345Z", "2024-02-29T23:59:59+02:00"}[r.Intn(3)]
	case schema.JSON:
		return []any{json.RawMessage(`{"a":1}`), json.RawMessage(`"12"`), json.RawMessage(`12`), json.RawMessage(`true`),
			json.RawMessage(`[1,"x"]`), json.RawMessage(`"2026-01-02"`)}[r.Intn(6)]
	case schema.Relation:
		return ids[r.Intn(len(ids))]
	case schema.Relations:
		out := []string{}
		for _, i := range r.Perm(len(ids))[:r.Intn(3)] {
			out = append(out, ids[i])
		}
		return out
	}
	return nil
}

func randomField(r *rand.Rand, name string) schema.FieldDefinition {
	f := schema.FieldDefinition{Name: name, Type: randomKinds[r.Intn(len(randomKinds))]}
	if f.Type == schema.Relation || f.Type == schema.Relations {
		f.Table = []string{"a", "b"}[r.Intn(2)]
		f.OnDelete = []schema.OnDelete{"", "empty", "cascade"}[r.Intn(3)]
		return f
	}
	if r.Intn(5) == 0 {
		f.Default = randomValue(r, f.Type, nil)
	}
	if r.Intn(6) == 0 {
		f.Required = true
	}
	if r.Intn(8) == 0 && f.Type != schema.JSON {
		f.Unique = true
	}
	if r.Intn(8) == 0 && (f.Type == schema.Text || f.Type == schema.Integer) {
		maximum := float64(r.Intn(6))
		f.Max = &maximum
	}
	return f
}

func mutateRandom(r *rand.Rand, d schema.Definition) schema.Definition {
	raw, err := json.Marshal(d)
	if err != nil {
		panic(err)
	}
	decoded, err := schema.DecodeDefinition(raw)
	if err != nil {
		panic(err)
	}
	c := *decoded
	for n := 1 + r.Intn(3); n > 0; n-- {
		switch k := r.Intn(9); {
		case k <= 1 || len(c.Fields) == 0:
			c.Fields = append(c.Fields, randomField(r, fmt.Sprintf("f%d", r.Intn(9))))
		case k == 2:
			i := r.Intn(len(c.Fields))
			c.Fields = slices.Delete(c.Fields, i, i+1)
		case k <= 5:
			i := r.Intn(len(c.Fields))
			c.Fields[i] = randomField(r, c.Fields[i].Name)
		case k == 6:
			i := r.Intn(len(c.Fields))
			if c.Fields[i].Was == "" {
				c.Fields[i].Was = c.Fields[i].Name
			}
			c.Fields[i].Name = fmt.Sprintf("f%d", r.Intn(9))
		case k == 7 && len(c.Fields) > 1:
			i, j := r.Intn(len(c.Fields)), r.Intn(len(c.Fields))
			if i != j && c.Fields[i].Was == "" && c.Fields[j].Was == "" {
				a, b := c.Fields[i].Name, c.Fields[j].Name
				c.Fields[i].Was, c.Fields[j].Was = a, b
				c.Fields[i].Name, c.Fields[j].Name = b, a
			}
		default:
			randomOptions(r, &c)
		}
	}
	return c
}

func randomOptions(r *rand.Rand, c *schema.Definition) {
	c.Indexes = nil
	if r.Intn(2) == 0 {
		f := c.Fields[r.Intn(len(c.Fields))]
		if f.Type != schema.Relations {
			c.Indexes = []schema.IndexDefinition{{Fields: []string{f.Name, "created_at"}, Unique: r.Intn(2) == 0}}
		}
	}
	c.API = r.Intn(2) == 0
	c.Public = nil
	if c.API {
		c.Public = &schema.PublicDefinition{Fields: []string{c.Fields[0].Name}, Where: map[string]any{}}
	}
}

func jsonOf(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func normalDefinition(d schema.Definition) map[string]any {
	var m map[string]any
	_ = json.Unmarshal([]byte(jsonOf(d)), &m)
	for _, f := range m["fields"].([]any) {
		delete(f.(map[string]any), "was")
		if f.(map[string]any)["on_delete"] == "refuse" {
			delete(f.(map[string]any), "on_delete")
		}
	}
	return m
}

// sameDefinition compares two normal definitions, a default by its presence alone.
func sameDefinition(a, b map[string]any) bool {
	index := func(m map[string]any) map[string]any {
		out := map[string]any{}
		for _, f := range m["fields"].([]any) {
			out[f.(map[string]any)["name"].(string)] = f
		}
		return out
	}
	x, y := index(a), index(b)
	for name, f := range y {
		if jsonOf(x[name]) == jsonOf(f) {
			continue
		}
		g, w := x[name].(map[string]any), f.(map[string]any)
		withDefault, wantDefault := g["default"], w["default"]
		delete(g, "default")
		delete(w, "default")
		if jsonOf(g) != jsonOf(w) || (withDefault == nil) != (wantDefault == nil) {
			return false
		}
	}
	indexes, wanted := jsonOf(a["indexes"]), jsonOf(b["indexes"])
	if wanted == "null" {
		wanted = "[]"
	}
	return len(x) == len(y) && indexes == wanted && jsonOf(a["public"]) == jsonOf(b["public"]) && a["api"] == b["api"]
}

func emptyValue(v any) bool {
	if v == nil {
		return true
	}
	list, ok := v.([]string)
	return ok && len(list) == 0
}
