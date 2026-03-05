package output

import (
	"fmt"
	"reflect"
	"strings"
)

// fieldName returns the exported name to use for a struct field.
// It checks the "json" tag first, then falls back to the field name.
func fieldName(f reflect.StructField) string {
	if tag := f.Tag.Get("json"); tag != "" {
		parts := strings.SplitN(tag, ",", 2)
		if parts[0] != "" && parts[0] != "-" {
			return parts[0]
		}
	}
	return f.Name
}

// structToMap converts a struct value to a map keyed by JSON tag or field name.
func structToMap(v reflect.Value) map[string]interface{} {
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return nil
	}
	t := v.Type()
	m := make(map[string]interface{}, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if !sf.IsExported() {
			continue
		}
		tag := sf.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name := fieldName(sf)
		m[name] = v.Field(i).Interface()
	}
	return m
}

// SelectFields filters a struct or map to only include specified fields.
// Returns a map with only the requested fields.
func SelectFields(data interface{}, fields []string) (map[string]interface{}, error) {
	if data == nil {
		return nil, fmt.Errorf("nil data")
	}
	if len(fields) == 0 {
		return nil, fmt.Errorf("no fields specified")
	}

	var m map[string]interface{}

	v := reflect.ValueOf(data)
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil, fmt.Errorf("nil data")
		}
		v = v.Elem()
	}

	switch v.Kind() {
	case reflect.Struct:
		m = structToMap(v)
	case reflect.Map:
		if v.Type().Key().Kind() != reflect.String {
			return nil, fmt.Errorf("unsupported map key type: %s", v.Type().Key().Kind())
		}
		m = make(map[string]interface{}, v.Len())
		for _, k := range v.MapKeys() {
			m[k.String()] = v.MapIndex(k).Interface()
		}
	default:
		return nil, fmt.Errorf("unsupported data type: %s", v.Kind())
	}

	wantSet := make(map[string]bool, len(fields))
	for _, f := range fields {
		wantSet[f] = true
	}

	result := make(map[string]interface{}, len(fields))
	for k, val := range m {
		if wantSet[k] {
			result[k] = val
		}
	}
	return result, nil
}

// SelectFieldsSlice filters a slice of structs to only include specified fields.
func SelectFieldsSlice(data interface{}, fields []string) ([]map[string]interface{}, error) {
	if data == nil {
		return nil, fmt.Errorf("nil data")
	}

	v := reflect.ValueOf(data)
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return nil, fmt.Errorf("nil data")
		}
		v = v.Elem()
	}

	if v.Kind() != reflect.Slice {
		return nil, fmt.Errorf("expected slice, got %s", v.Kind())
	}

	result := make([]map[string]interface{}, 0, v.Len())
	for i := 0; i < v.Len(); i++ {
		sel, err := SelectFields(v.Index(i).Interface(), fields)
		if err != nil {
			return nil, fmt.Errorf("element %d: %w", i, err)
		}
		result = append(result, sel)
	}
	return result, nil
}

// AvailableFields returns all available field names from a struct type.
// For slices, it inspects the element type.
func AvailableFields(data interface{}) []string {
	if data == nil {
		return nil
	}

	t := reflect.TypeOf(data)
	for t.Kind() == reflect.Ptr || t.Kind() == reflect.Slice {
		t = t.Elem()
	}

	if t.Kind() != reflect.Struct {
		return nil
	}

	var names []string
	for i := 0; i < t.NumField(); i++ {
		sf := t.Field(i)
		if !sf.IsExported() {
			continue
		}
		tag := sf.Tag.Get("json")
		if tag == "-" {
			continue
		}
		names = append(names, fieldName(sf))
	}
	return names
}
