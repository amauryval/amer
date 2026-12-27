package schema

import (
	"encoding/json"
	"time"
)

func parseText(text string) (any, bool) {
	return text, true
}

func parseInteger(text string) (any, bool) {
	return convertInteger(json.Number(text))
}

func parseDecimal(text string) (any, bool) {
	return convertDecimal(json.Number(text))
}

func parseBoolean(text string) (any, bool) {
	return storeBoolean(text == "true"), text == "true" || text == "false"
}

func parseDate(text string) (any, bool) {
	return convertDate(text)
}

// parseInstant takes an instant, or a day read as its first instant.
func parseInstant(text string) (any, bool) {
	if day, err := time.Parse(dateLayout, text); err == nil {
		return convertInstant(day)
	}
	return convertInstant(text)
}
