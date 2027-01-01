package settings

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

func setMapView(v *Values, given any, problems *schema.Problems) {
	const name = "map_view"
	text, ok := given.(string)
	if !ok {
		wrongType(name, "string", problems)
		return
	}
	if text != "" && !validMapView(text) {
		problems.Add(name, schema.CodePattern, nil)
		return
	}
	v.MapView = text
}

var decimalCoordinate = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`)

func validMapView(text string) bool {
	parts := strings.Split(text, "/")
	if len(text) > 80 || len(parts) != 3 {
		return false
	}
	bounds := [][2]float64{{0, 22}, {-90, 90}, {-180, 180}}
	for i, part := range parts {
		if !decimalCoordinate.MatchString(part) {
			return false
		}
		value, err := strconv.ParseFloat(part, 64)
		if err != nil || value < bounds[i][0] || value > bounds[i][1] {
			return false
		}
	}
	return true
}
