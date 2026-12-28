package schema

import (
	"fmt"
	"regexp"
)

// constrain copies to a field what its block says beyond its type, once checked.
func constrain(field *Field, said fieldBlock) error {
	takes := kinds[field.Type].takes
	switch {
	case said.pattern != nil && takes&takesPattern == 0:
		return refusal("pattern", CodeUnknown, nil, "the type %s takes no pattern", field.Type)
	case (said.min != nil || said.max != nil) && takes&takesBounds == 0:
		return refusal("min", CodeUnknown, nil, "the type %s takes no bounds", field.Type)
	case said.values != nil && takes&takesValues == 0:
		return refusal("values", CodeUnknown, nil, "the type %s takes no values", field.Type)
	case said.target != nil && takes&takesTarget == 0:
		return refusal("table", CodeUnknown, nil, "the type %s takes no table", field.Type)
	case said.onDelete != nil && takes&takesTarget == 0:
		return refusal("on_delete", CodeUnknown, nil, "the type %s takes no on_delete", field.Type)
	case said.accept != nil && takes&takesAccept == 0:
		return refusal("accept", CodeUnknown, nil, "the type %s takes no accept", field.Type)
	case said.min != nil && said.max != nil && *said.min > *said.max:
		return refusal("max", CodeMin, map[string]any{"min": *said.min}, "min is greater than max")
	}
	field.Min, field.Max = said.min, said.max
	if said.pattern != nil {
		if err := compile(field, *said.pattern); err != nil {
			return err
		}
	}
	if takes&takesTarget != 0 {
		if err := point(field, said); err != nil {
			return err
		}
	}
	if takes&takesAccept != 0 {
		if err := accept(field, said.accept); err != nil {
			return err
		}
	}
	return allow(field, said.values)
}

func compile(field *Field, pattern string) error {
	if _, err := regexp.Compile(pattern); err != nil {
		return invalidPattern(pattern, err)
	}
	compiled, err := regexp.Compile("^(?:" + pattern + ")$")
	if err != nil {
		return invalidPattern(pattern, err)
	}
	field.Pattern, field.pattern = pattern, compiled
	return nil
}

func invalidPattern(pattern string, err error) error {
	return refusal("pattern", CodePattern, map[string]any{"pattern": pattern}, "invalid pattern: %v", err)
}

func point(field *Field, said fieldBlock) error {
	field.Target, field.OnDelete = *said.target, Refuse
	if said.onDelete != nil {
		field.OnDelete = *said.onDelete
	}
	switch field.OnDelete {
	case Refuse, Cascade:
		return nil
	case Empty:
		if field.Required {
			return refusal("on_delete", CodeRequired, nil, "on_delete empty on a required relation")
		}
		return nil
	default:
		return refusal("on_delete", CodeValues, map[string]any{"values": []OnDelete{Refuse, Cascade, Empty}},
			"unknown on_delete %q", field.OnDelete)
	}
}

func allow(field *Field, values []any) error {
	if values == nil {
		return nil
	}
	if len(values) == 0 {
		return refusal("values", CodeRequired, nil, "no allowed value")
	}
	for _, given := range values {
		stored, ok := literal(field.Type, given)
		if !ok {
			return wrongValue("values", given, field.Type)
		}
		field.Values = append(field.Values, stored)
	}
	return nil
}

// literal turns a value written in a block into its stored form.
func literal(typ Type, given any) (any, bool) {
	if given == nil {
		return nil, false
	}
	value, ok := kinds[typ].convert(given)
	if !ok || value == nil {
		return nil, false
	}
	return kinds[typ].store(value), true
}

// ruleError is what a rule refuses: its text for a component file, its code for a definition.
type ruleError struct {
	property, code, text string
	params               map[string]any
}

func (e *ruleError) Error() string {
	return e.text
}

func refusal(property, code string, params map[string]any, format string, args ...any) error {
	return &ruleError{property: property, code: code, params: params, text: fmt.Sprintf(format, args...)}
}

func wrongValue(property string, given any, typ Type) error {
	return refusal(property, CodeType, map[string]any{"type": string(typ)}, "the value %v is not of the type %s", given, typ)
}
