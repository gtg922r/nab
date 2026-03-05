// Package schema provides API resource schema definitions for nab's
// introspection system. Agents and users can query schemas to discover
// available fields, endpoints, and example commands.
package schema

import "sort"

// Schema represents an API resource schema.
type Schema struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Endpoints   []Endpoint `json:"endpoints"`
	Fields      []Field    `json:"fields"`
	Examples    []Example  `json:"examples"`
}

// Endpoint describes an API endpoint for a resource.
type Endpoint struct {
	Method      string      `json:"method"`
	Path        string      `json:"path"`
	Description string      `json:"description"`
	Parameters  []Parameter `json:"parameters,omitempty"`
}

// Parameter describes a parameter for an API endpoint.
type Parameter struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Required    bool   `json:"required"`
	Description string `json:"description"`
}

// Field describes a field on an API resource.
type Field struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
	Nullable    bool   `json:"nullable,omitempty"`
	ReadOnly    bool   `json:"read_only,omitempty"`
}

// Example describes a usage example for a resource.
type Example struct {
	Description string `json:"description"`
	Command     string `json:"command"`
}

// Registry holds all registered schemas keyed by resource name.
var Registry = map[string]*Schema{}

func init() {
	registerBudgetSchema()
	registerAccountSchema()
	registerCategorySchema()
	registerTransactionSchema()
	registerPayeeSchema()
	registerMonthSchema()
	registerScheduledTransactionSchema()
}

// Get returns a schema by resource name.
func Get(name string) (*Schema, bool) {
	s, ok := Registry[name]
	return s, ok
}

// List returns all available schema names in sorted order.
func List() []string {
	names := make([]string, 0, len(Registry))
	for name := range Registry {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
