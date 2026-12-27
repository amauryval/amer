package schema

import (
	"bytes"
	"encoding/json"
	"math"
	"strconv"
	"time"
)

// InstantLayout is how an instant is stored, in UTC.
const InstantLayout = "2006-01-02T15:04:05.000Z"

const (
	dateLayout     = "2006-01-02"
	zonelessMoment = "2006-01-02T15:04:05.999999999"
)

func convertRaw(value any) (any, bool) {
	switch v := value.(type) {
	case nil, int64, float64, string, []byte:
		return v, true
	case int:
		return int64(v), true
	case bool, time.Time:
		return storeRaw(v), true
	default:
		return nil, false
	}
}

func storeRaw(value any) any {
	switch v := value.(type) {
	case bool:
		return storeBoolean(v)
	case time.Time:
		return v.UTC().Format(InstantLayout)
	default:
		return value
	}
}

func convertText(value any) (any, bool) {
	text, ok := value.(string)
	return text, ok
}

func convertInteger(value any) (any, bool) {
	switch v := value.(type) {
	case int:
		return int64(v), true
	case int8:
		return int64(v), true
	case int16:
		return int64(v), true
	case int32:
		return int64(v), true
	case int64:
		return v, true
	case uint:
		return int64(v), uint64(v) <= math.MaxInt64
	case uint8:
		return int64(v), true
	case uint16:
		return int64(v), true
	case uint32:
		return int64(v), true
	case uint64:
		return int64(v), v <= math.MaxInt64
	case json.Number:
		parsed, err := strconv.ParseInt(string(v), 10, 64)
		return parsed, err == nil
	default:
		return nil, false
	}
}

func convertDecimal(value any) (any, bool) {
	var number float64
	switch v := value.(type) {
	case float64:
		number = v
	case float32:
		number = float64(v)
	case json.Number:
		parsed, err := strconv.ParseFloat(string(v), 64)
		if err != nil {
			return nil, false
		}
		number = parsed
	default:
		integer, ok := convertInteger(value)
		if !ok {
			return nil, false
		}
		number = float64(integer.(int64))
	}
	return number, !math.IsNaN(number) && !math.IsInf(number, 0)
}

func convertBoolean(value any) (any, bool) {
	boolean, ok := value.(bool)
	return boolean, ok
}

func storeBoolean(value any) any {
	if value == true {
		return int64(1)
	}
	return int64(0)
}

func serveBoolean(value any) any {
	switch value {
	case int64(0):
		return false
	case int64(1):
		return true
	default:
		return value
	}
}

func convertDate(value any) (any, bool) {
	switch v := value.(type) {
	case time.Time:
		return v.Format(dateLayout), v.Year() >= 0 && v.Year() <= 9999
	case string:
		_, err := time.Parse(dateLayout, v)
		return v, err == nil
	default:
		return nil, false
	}
}

// convertInstant takes a time, or a text with a zone or without one, read as UTC.
func convertInstant(value any) (any, bool) {
	var moment time.Time
	switch v := value.(type) {
	case time.Time:
		moment = v
	case string:
		parsed, err := time.Parse(time.RFC3339Nano, v)
		if err != nil {
			parsed, err = time.Parse(zonelessMoment, v)
		}
		if err != nil {
			return nil, false
		}
		moment = parsed
	default:
		return nil, false
	}
	moment = moment.UTC()
	return moment.Format(InstantLayout), moment.Year() >= 0 && moment.Year() <= 9999
}

// convertJSON returns the compact text of a value; a JSON null is no value.
func convertJSON(value any) (any, bool) {
	var out bytes.Buffer
	switch v := value.(type) {
	case []byte:
		return nil, false
	case json.RawMessage:
		if json.Compact(&out, v) != nil {
			return nil, false
		}
	default:
		encoder := json.NewEncoder(&out)
		encoder.SetEscapeHTML(false)
		if encoder.Encode(v) != nil {
			return nil, false
		}
		out.Truncate(out.Len() - 1)
	}
	if out.String() == "null" {
		return nil, true
	}
	return json.RawMessage(out.Bytes()), true
}

func storeJSON(value any) any {
	if raw, ok := value.(json.RawMessage); ok {
		return string(raw)
	}
	return value
}

func serveJSON(value any) any {
	if text, ok := value.(string); ok && json.Valid([]byte(text)) {
		return json.RawMessage(text)
	}
	return value
}

// serveList reads a list gathered as a JSON array, as a read of the records does.
func serveList(value any) any {
	text, ok := value.(string)
	if !ok {
		return value
	}
	list := []string{}
	if json.Unmarshal([]byte(text), &list) != nil {
		return value
	}
	return list
}

func convertList(value any) (any, bool) {
	switch v := value.(type) {
	case nil:
		return []string{}, true
	case []string:
		return append([]string{}, v...), true
	case []any:
		list := make([]string, len(v))
		for i, element := range v {
			text, ok := element.(string)
			if !ok {
				return nil, false
			}
			list[i] = text
		}
		return list, true
	default:
		return nil, false
	}
}
