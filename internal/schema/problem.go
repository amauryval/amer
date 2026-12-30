package schema

// The codes of a problem of a write.
const (
	CodeRequired      = "required"
	CodeType          = "type"
	CodePattern       = "pattern"
	CodeMin           = "min"
	CodeMax           = "max"
	CodeValues        = "values"
	CodeUnique        = "unique"
	CodeUnknownRecord = "unknown_record"
	CodeDuplicate     = "duplicate"
	CodeUnknown       = "unknown"
	CodeReadOnly      = "read_only"
	CodeAccept        = "accept"
	CodeReserved      = "reserved"
	CodeTaken         = "taken"
	CodeShape         = "shape"
)

// Problem is what is wrong with one field of a write.
type Problem struct {
	Path   string         `json:"path"`
	Code   string         `json:"code"`
	Params map[string]any `json:"params,omitempty"`
}
