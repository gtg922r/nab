package schema

import (
	"sort"
	"testing"
)

var expectedSchemas = []string{
	"account",
	"budget",
	"category",
	"month",
	"payee",
	"scheduled_transaction",
	"transaction",
}

func TestAllSchemasRegistered(t *testing.T) {
	for _, name := range expectedSchemas {
		if _, ok := Get(name); !ok {
			t.Errorf("schema %q not registered", name)
		}
	}
	if len(Registry) != len(expectedSchemas) {
		t.Errorf("expected %d schemas, got %d", len(expectedSchemas), len(Registry))
	}
}

func TestGetReturnsCorrectSchema(t *testing.T) {
	for _, name := range expectedSchemas {
		s, ok := Get(name)
		if !ok {
			t.Fatalf("Get(%q) returned not-ok", name)
		}
		if s.Name != name {
			t.Errorf("Get(%q).Name = %q, want %q", name, s.Name, name)
		}
	}
}

func TestGetUnknownReturnsFalse(t *testing.T) {
	_, ok := Get("nonexistent")
	if ok {
		t.Error("Get(\"nonexistent\") should return false")
	}
}

func TestListReturnsSortedNames(t *testing.T) {
	names := List()
	if len(names) != len(expectedSchemas) {
		t.Fatalf("List() returned %d names, want %d", len(names), len(expectedSchemas))
	}
	if !sort.StringsAreSorted(names) {
		t.Errorf("List() not sorted: %v", names)
	}
	for i, name := range expectedSchemas {
		if names[i] != name {
			t.Errorf("List()[%d] = %q, want %q", i, names[i], name)
		}
	}
}

func TestEachSchemaHasEndpointsAndFields(t *testing.T) {
	for _, name := range expectedSchemas {
		s, _ := Get(name)
		if len(s.Endpoints) == 0 {
			t.Errorf("schema %q has no endpoints", name)
		}
		if len(s.Fields) == 0 {
			t.Errorf("schema %q has no fields", name)
		}
	}
}

func TestEachSchemaHasDescription(t *testing.T) {
	for _, name := range expectedSchemas {
		s, _ := Get(name)
		if s.Description == "" {
			t.Errorf("schema %q has empty description", name)
		}
	}
}

func TestFieldsHaveRequiredAttributes(t *testing.T) {
	for _, name := range expectedSchemas {
		s, _ := Get(name)
		for i, f := range s.Fields {
			if f.Name == "" {
				t.Errorf("schema %q field[%d] has empty name", name, i)
			}
			if f.Type == "" {
				t.Errorf("schema %q field %q has empty type", name, f.Name)
			}
			if f.Description == "" {
				t.Errorf("schema %q field %q has empty description", name, f.Name)
			}
		}
	}
}

func TestEndpointsHaveRequiredAttributes(t *testing.T) {
	for _, name := range expectedSchemas {
		s, _ := Get(name)
		for i, e := range s.Endpoints {
			if e.Method == "" {
				t.Errorf("schema %q endpoint[%d] has empty method", name, i)
			}
			if e.Path == "" {
				t.Errorf("schema %q endpoint[%d] has empty path", name, i)
			}
			if e.Description == "" {
				t.Errorf("schema %q endpoint[%d] has empty description", name, i)
			}
		}
	}
}
