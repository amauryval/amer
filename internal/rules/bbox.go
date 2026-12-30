package rules

import (
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

const opBox = "bbox"

// rectangle is what a bbox filter asks, edges included.
type rectangle struct{ xmin, ymin, xmax, ymax float64 }

// parseRectangle reads xmin,ymin,xmax,ymax, finite numbers, each minimum at most its maximum.
func parseRectangle(text string) (any, *schema.Problem) {
	refused := &schema.Problem{Code: schema.CodeType, Params: map[string]any{"type": opBox}}
	parts := strings.Split(text, ",")
	if len(parts) != 4 {
		return nil, refused
	}
	var edges [4]float64
	number := schema.Field{Type: schema.Decimal}
	for i, part := range parts {
		value, problem := number.Parse(part)
		if problem != nil {
			return nil, refused
		}
		edges[i] = value.(float64)
	}
	asked := rectangle{edges[0], edges[1], edges[2], edges[3]}
	if asked.xmin > asked.xmax || asked.ymin > asked.ymax {
		return nil, refused
	}
	return asked, nil
}

// touching keeps the records whose bounding box touches the rectangle, by the index of the boxes.
func touching(table string, field *schema.Field, values []any) []clause {
	box := schema.Quote(schema.BoxTable(table, field.Name))
	clauses := make([]clause, len(values))
	for i, value := range values {
		asked, _ := value.(rectangle)
		clauses[i] = clause{
			sql: schema.Quote(schema.ColumnRowID) + " IN (SELECT id FROM " + box +
				" WHERE xmax >= ? AND xmin <= ? AND ymax >= ? AND ymin <= ?)",
			args: []any{asked.xmin, asked.xmax, asked.ymin, asked.ymax},
		}
	}
	return clauses
}

// boxed reports a filter by rectangle among those asked, on a field it may be asked of.
func (v *View) boxed(asked map[string][]string) bool {
	for name := range asked {
		parts := filterParam.FindStringSubmatch(name)
		if parts == nil || parts[2] != opBox {
			continue
		}
		if field := v.byName[parts[1]]; field != nil && field.Can(schema.TakesBox) {
			return true
		}
	}
	return false
}
