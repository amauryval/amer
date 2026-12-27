package schema

import (
	"errors"
	"fmt"
	"regexp"
)

// constrain copies to a field what its block says beyond its type, once checked.
func constrain(field *Field, said fieldBlock) error {
	takes := kinds[field.Type].takes
	switch {
	case said.pattern != nil && takes&takesPattern == 0:
		return fmt.Errorf("the type %s takes no pattern", field.Type)
	case (said.min != nil || said.max != nil) && takes&takesBounds == 0:
		return fmt.Errorf("the type %s takes no bounds", field.Type)
	case said.values != nil && takes&takesValues == 0:
		return fmt.Errorf("the type %s takes no values", field.Type)
	case (said.target != nil || said.onDelete != nil) && takes&takesTarget == 0:
		return fmt.Errorf("the type %s takes no table nor on_delete", field.Type)
	case said.min != nil && said.max != nil && *said.min > *said.max:
		return errors.New("min is greater than max")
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
	return allow(field, said.values)
}

func compile(field *Field, pattern string) error {
	if _, err := regexp.Compile(pattern); err != nil {
		return fmt.Errorf("invalid pattern: %w", err)
	}
	compiled, err := regexp.Compile("^(?:" + pattern + ")$")
	if err != nil {
		return fmt.Errorf("invalid pattern: %w", err)
	}
	field.Pattern, field.pattern = pattern, compiled
	return nil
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
			return errors.New("on_delete empty on a required relation")
		}
		return nil
	default:
		return fmt.Errorf("unknown on_delete %q", field.OnDelete)
	}
}

func allow(field *Field, values []any) error {
	if values == nil {
		return nil
	}
	if len(values) == 0 {
		return errors.New("no allowed value")
	}
	for _, given := range values {
		stored, ok := literal(field.Type, given)
		if !ok {
			return fmt.Errorf("the value %v is not of the type %s", given, field.Type)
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
