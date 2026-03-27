package opengraph

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
)

var kindPattern = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// ValidateNode checks that a node complies with the OpenGraph schema.
func ValidateNode(n *Node) error {
	if n.ID == "" {
		return fmt.Errorf("node id is required")
	}
	if len(n.Kinds) == 0 {
		return fmt.Errorf("node %q must have at least one kind", n.ID)
	}
	if len(n.Kinds) > 3 {
		return fmt.Errorf("node %q has %d kinds, maximum is 3", n.ID, len(n.Kinds))
	}
	for _, k := range n.Kinds {
		if !kindPattern.MatchString(k) {
			return fmt.Errorf("node %q kind %q does not match pattern %s", n.ID, k, kindPattern.String())
		}
	}
	if err := ValidateProperties(n.Properties); err != nil {
		return fmt.Errorf("node %q: %w", n.ID, err)
	}
	return nil
}

// ValidateEdge checks that an edge complies with the OpenGraph schema.
func ValidateEdge(e *Edge) error {
	if e.Kind == "" {
		return fmt.Errorf("edge kind is required")
	}
	if !kindPattern.MatchString(e.Kind) {
		return fmt.Errorf("edge kind %q does not match pattern %s", e.Kind, kindPattern.String())
	}
	if e.Start.Value == "" {
		return fmt.Errorf("edge %q start value is required", e.Kind)
	}
	if e.End.Value == "" {
		return fmt.Errorf("edge %q end value is required", e.Kind)
	}
	if err := ValidateProperties(e.Properties); err != nil {
		return fmt.Errorf("edge %q: %w", e.Kind, err)
	}
	return nil
}

// ValidateProperties checks that property values are primitives or
// homogeneous arrays of primitives. Property names must be lowercase.
// The reserved name "objectid" is not allowed.
func ValidateProperties(props map[string]interface{}) error {
	for key, value := range props {
		if key != strings.ToLower(key) {
			return fmt.Errorf("property name %q must be lowercase", key)
		}
		if key == "objectid" {
			return fmt.Errorf("property name %q is reserved", key)
		}
		if value == nil {
			continue
		}
		if err := validatePropertyValue(key, value); err != nil {
			return err
		}
	}
	return nil
}

func validatePropertyValue(key string, value interface{}) error {
	switch value.(type) {
	case string, bool, int, int32, int64, float32, float64:
		return nil
	}

	// Check for slice types
	rv := reflect.ValueOf(value)
	if rv.Kind() == reflect.Slice {
		if rv.Len() == 0 {
			return nil
		}
		// Check homogeneity: all elements must be the same primitive type
		firstType := reflect.TypeOf(rv.Index(0).Interface())
		for i := 0; i < rv.Len(); i++ {
			elem := rv.Index(i).Interface()
			if !isPrimitive(elem) {
				return fmt.Errorf("property %q: array element at index %d is not a primitive type", key, i)
			}
			if reflect.TypeOf(elem) != firstType {
				return fmt.Errorf("property %q: array is not homogeneous (index %d type %T differs from %v)", key, i, elem, firstType)
			}
		}
		return nil
	}

	return fmt.Errorf("property %q: value of type %T is not a primitive or array of primitives", key, value)
}

func isPrimitive(v interface{}) bool {
	switch v.(type) {
	case string, bool, int, int32, int64, float32, float64:
		return true
	}
	return false
}
