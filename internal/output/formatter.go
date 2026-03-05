package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"sort"
	"strings"
	"text/tabwriter"
)

// Format represents an output format.
type Format string

const (
	FormatJSON   Format = "json"
	FormatTable  Format = "table"
	FormatCSV    Format = "csv"
	FormatNDJSON Format = "ndjson"
)

// Formatter writes data in a configured output format.
type Formatter struct {
	format       Format
	fields       []string
	writer       io.Writer
	noColor      bool
	humanAmounts bool
}

// Option configures a Formatter.
type Option func(*Formatter)

// New creates a Formatter with the given options.
func New(w io.Writer, opts ...Option) *Formatter {
	f := &Formatter{
		format: FormatJSON,
		writer: w,
	}
	for _, o := range opts {
		o(f)
	}
	return f
}

// WithFormat sets the output format.
func WithFormat(f Format) Option {
	return func(fm *Formatter) { fm.format = f }
}

// WithFields sets the field filter list.
func WithFields(fields []string) Option {
	return func(fm *Formatter) { fm.fields = fields }
}

// WithNoColor disables color output.
func WithNoColor(b bool) Option {
	return func(fm *Formatter) { fm.noColor = b }
}

// WithHumanAmounts enables converting milliunits to human-readable currency.
func WithHumanAmounts(b bool) Option {
	return func(fm *Formatter) { fm.humanAmounts = b }
}

// Output writes data in the configured format.
// data can be a struct, a slice of structs, or raw JSON bytes.
func (f *Formatter) Output(data interface{}) error {
	return f.OutputWithMeta(data, nil)
}

// OutputWithMeta wraps data with metadata (e.g., server_knowledge).
func (f *Formatter) OutputWithMeta(data interface{}, meta map[string]interface{}) error {
	// Apply field filtering if configured.
	filtered, err := f.applyFieldFilter(data)
	if err != nil {
		return err
	}

	switch f.format {
	case FormatJSON:
		return f.outputJSON(filtered, meta)
	case FormatTable:
		return f.outputTable(filtered)
	case FormatCSV:
		return f.outputCSV(filtered)
	case FormatNDJSON:
		return f.outputNDJSON(filtered)
	default:
		return fmt.Errorf("unsupported format: %s", f.format)
	}
}

// Error outputs a structured error.
func (f *Formatter) Error(err error) error {
	envelope := map[string]interface{}{
		"error": err.Error(),
	}
	enc := json.NewEncoder(f.writer)
	enc.SetIndent("", "  ")
	return enc.Encode(envelope)
}

func (f *Formatter) applyFieldFilter(data interface{}) (interface{}, error) {
	if len(f.fields) == 0 {
		return data, nil
	}

	v := reflect.ValueOf(data)
	for v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	switch v.Kind() {
	case reflect.Slice:
		return SelectFieldsSlice(data, f.fields)
	case reflect.Struct:
		return SelectFields(data, f.fields)
	case reflect.Map:
		return SelectFields(data, f.fields)
	default:
		return data, nil
	}
}

// --- JSON output ---

func (f *Formatter) outputJSON(data interface{}, meta map[string]interface{}) error {
	envelope := make(map[string]interface{})
	envelope["data"] = data
	for k, v := range meta {
		envelope[k] = v
	}

	enc := json.NewEncoder(f.writer)
	enc.SetIndent("", "  ")
	return enc.Encode(envelope)
}

// --- Table output ---

func (f *Formatter) outputTable(data interface{}) error {
	rows, columns := f.extractRowsAndColumns(data)
	if len(columns) == 0 {
		return nil
	}

	w := tabwriter.NewWriter(f.writer, 0, 0, 2, ' ', 0)

	// Header.
	fmt.Fprintln(w, strings.Join(columns, "\t"))

	// Separator.
	seps := make([]string, len(columns))
	for i, c := range columns {
		seps[i] = strings.Repeat("-", len(c))
	}
	fmt.Fprintln(w, strings.Join(seps, "\t"))

	// Data rows.
	for _, row := range rows {
		vals := make([]string, len(columns))
		for i, col := range columns {
			val, ok := row[col]
			if !ok {
				vals[i] = ""
				continue
			}
			vals[i] = f.formatTableValue(col, val)
		}
		fmt.Fprintln(w, strings.Join(vals, "\t"))
	}

	return w.Flush()
}

func (f *Formatter) formatTableValue(column string, val interface{}) string {
	// Handle currency amounts.
	if f.humanAmounts && isAmountField(column) {
		if millis, ok := toInt64(val); ok {
			formatted := FormatAmount(millis, "$")
			if !f.noColor {
				if millis < 0 {
					return "\033[31m" + formatted + "\033[0m" // red
				} else if millis > 0 {
					return "\033[32m" + formatted + "\033[0m" // green
				}
			}
			return formatted
		}
	}

	s := fmt.Sprintf("%v", val)
	// Truncate long text fields.
	if isTextField(column) && len(s) > 40 {
		s = s[:37] + "..."
	}
	return s
}

func isAmountField(name string) bool {
	n := strings.ToLower(name)
	for _, kw := range []string{"amount", "balance", "budgeted", "activity", "income", "debt"} {
		if strings.Contains(n, kw) {
			return true
		}
	}
	return false
}

func isTextField(name string) bool {
	n := strings.ToLower(name)
	for _, kw := range []string{"memo", "note", "notes", "name", "payee"} {
		if strings.Contains(n, kw) {
			return true
		}
	}
	return false
}

func toInt64(val interface{}) (int64, bool) {
	v := reflect.ValueOf(val)
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int(), true
	case reflect.Float32, reflect.Float64:
		return int64(v.Float()), true
	default:
		return 0, false
	}
}

func (f *Formatter) extractRowsAndColumns(data interface{}) ([]map[string]interface{}, []string) {
	v := reflect.ValueOf(data)
	for v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	var rows []map[string]interface{}

	switch v.Kind() {
	case reflect.Slice:
		for i := 0; i < v.Len(); i++ {
			elem := v.Index(i)
			if m := toMapRow(elem); m != nil {
				rows = append(rows, m)
			}
		}
	case reflect.Struct:
		if m := structToMap(v); m != nil {
			rows = append(rows, m)
		}
	case reflect.Map:
		if m := mapToRow(v); m != nil {
			rows = append(rows, m)
		}
	default:
		return nil, nil
	}

	if len(rows) == 0 {
		return nil, nil
	}

	// Determine column order.
	var columns []string
	if len(f.fields) > 0 {
		columns = f.fields
	} else {
		// Collect all keys from first row for stable ordering.
		colSet := make(map[string]bool)
		for k := range rows[0] {
			colSet[k] = true
		}
		for k := range colSet {
			columns = append(columns, k)
		}
		sort.Strings(columns)
	}

	return rows, columns
}

func toMapRow(v reflect.Value) map[string]interface{} {
	for v.Kind() == reflect.Ptr || v.Kind() == reflect.Interface {
		v = v.Elem()
	}
	switch v.Kind() {
	case reflect.Struct:
		return structToMap(v)
	case reflect.Map:
		return mapToRow(v)
	default:
		return nil
	}
}

func mapToRow(v reflect.Value) map[string]interface{} {
	if v.Kind() != reflect.Map {
		return nil
	}
	m := make(map[string]interface{}, v.Len())
	for _, k := range v.MapKeys() {
		m[fmt.Sprintf("%v", k.Interface())] = v.MapIndex(k).Interface()
	}
	return m
}

// --- CSV output ---

func (f *Formatter) outputCSV(data interface{}) error {
	rows, columns := f.extractRowsAndColumns(data)
	if len(columns) == 0 {
		return nil
	}

	w := csv.NewWriter(f.writer)

	// Header.
	if err := w.Write(columns); err != nil {
		return err
	}

	// Data rows.
	for _, row := range rows {
		record := make([]string, len(columns))
		for i, col := range columns {
			val, ok := row[col]
			if !ok {
				record[i] = ""
			} else {
				record[i] = fmt.Sprintf("%v", val)
			}
		}
		if err := w.Write(record); err != nil {
			return err
		}
	}

	w.Flush()
	return w.Error()
}

// --- NDJSON output ---

func (f *Formatter) outputNDJSON(data interface{}) error {
	v := reflect.ValueOf(data)
	for v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	enc := json.NewEncoder(f.writer)
	enc.SetEscapeHTML(false)

	switch v.Kind() {
	case reflect.Slice:
		for i := 0; i < v.Len(); i++ {
			if err := enc.Encode(v.Index(i).Interface()); err != nil {
				return err
			}
		}
		return nil
	default:
		return enc.Encode(data)
	}
}
