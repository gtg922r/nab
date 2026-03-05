package output

import (
	"reflect"
	"sort"
	"testing"
)

type sampleStruct struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Amount int64  `json:"amount"`
	Hidden string `json:"-"`
	NoTag  string
}

func TestSelectFields(t *testing.T) {
	s := sampleStruct{ID: "abc", Name: "Test", Amount: 50000, Hidden: "secret", NoTag: "visible"}

	t.Run("select subset", func(t *testing.T) {
		result, err := SelectFields(s, []string{"id", "name"})
		if err != nil {
			t.Fatal(err)
		}
		if len(result) != 2 {
			t.Errorf("expected 2 fields, got %d", len(result))
		}
		if result["id"] != "abc" {
			t.Errorf("expected id=abc, got %v", result["id"])
		}
		if result["name"] != "Test" {
			t.Errorf("expected name=Test, got %v", result["name"])
		}
	})

	t.Run("hidden field excluded", func(t *testing.T) {
		result, err := SelectFields(s, []string{"id", "Hidden"})
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := result["Hidden"]; ok {
			t.Error("Hidden field should not be included")
		}
	})

	t.Run("missing field silently excluded", func(t *testing.T) {
		result, err := SelectFields(s, []string{"id", "nonexistent"})
		if err != nil {
			t.Fatal(err)
		}
		if len(result) != 1 {
			t.Errorf("expected 1 field, got %d", len(result))
		}
	})

	t.Run("pointer to struct", func(t *testing.T) {
		result, err := SelectFields(&s, []string{"id"})
		if err != nil {
			t.Fatal(err)
		}
		if result["id"] != "abc" {
			t.Errorf("expected id=abc, got %v", result["id"])
		}
	})

	t.Run("map input", func(t *testing.T) {
		m := map[string]interface{}{"a": 1, "b": 2, "c": 3}
		result, err := SelectFields(m, []string{"a", "c"})
		if err != nil {
			t.Fatal(err)
		}
		if len(result) != 2 {
			t.Errorf("expected 2 fields, got %d", len(result))
		}
	})

	t.Run("nil data", func(t *testing.T) {
		_, err := SelectFields(nil, []string{"id"})
		if err == nil {
			t.Error("expected error for nil data")
		}
	})

	t.Run("no fields", func(t *testing.T) {
		_, err := SelectFields(s, nil)
		if err == nil {
			t.Error("expected error for empty fields")
		}
	})

	t.Run("field without json tag", func(t *testing.T) {
		result, err := SelectFields(s, []string{"NoTag"})
		if err != nil {
			t.Fatal(err)
		}
		if result["NoTag"] != "visible" {
			t.Errorf("expected NoTag=visible, got %v", result["NoTag"])
		}
	})
}

func TestSelectFieldsSlice(t *testing.T) {
	items := []sampleStruct{
		{ID: "1", Name: "A", Amount: 100},
		{ID: "2", Name: "B", Amount: 200},
	}

	t.Run("basic slice", func(t *testing.T) {
		result, err := SelectFieldsSlice(items, []string{"id", "name"})
		if err != nil {
			t.Fatal(err)
		}
		if len(result) != 2 {
			t.Fatalf("expected 2 items, got %d", len(result))
		}
		if result[0]["id"] != "1" {
			t.Errorf("expected first id=1, got %v", result[0]["id"])
		}
		if result[1]["name"] != "B" {
			t.Errorf("expected second name=B, got %v", result[1]["name"])
		}
	})

	t.Run("nil slice", func(t *testing.T) {
		_, err := SelectFieldsSlice(nil, []string{"id"})
		if err == nil {
			t.Error("expected error for nil data")
		}
	})

	t.Run("non-slice", func(t *testing.T) {
		_, err := SelectFieldsSlice("notaslice", []string{"id"})
		if err == nil {
			t.Error("expected error for non-slice")
		}
	})
}

func TestAvailableFields(t *testing.T) {
	t.Run("struct", func(t *testing.T) {
		fields := AvailableFields(sampleStruct{})
		sort.Strings(fields)
		expected := []string{"NoTag", "amount", "id", "name"}
		if !reflect.DeepEqual(fields, expected) {
			t.Errorf("got %v, want %v", fields, expected)
		}
	})

	t.Run("pointer to struct", func(t *testing.T) {
		fields := AvailableFields(&sampleStruct{})
		if len(fields) != 4 {
			t.Errorf("expected 4 fields, got %d: %v", len(fields), fields)
		}
	})

	t.Run("slice of struct", func(t *testing.T) {
		fields := AvailableFields([]sampleStruct{})
		if len(fields) != 4 {
			t.Errorf("expected 4 fields, got %d: %v", len(fields), fields)
		}
	})

	t.Run("nil", func(t *testing.T) {
		fields := AvailableFields(nil)
		if fields != nil {
			t.Errorf("expected nil for nil input, got %v", fields)
		}
	})

	t.Run("non-struct", func(t *testing.T) {
		fields := AvailableFields(42)
		if fields != nil {
			t.Errorf("expected nil for non-struct, got %v", fields)
		}
	})
}
