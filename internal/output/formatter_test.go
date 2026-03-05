package output

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

type testTransaction struct {
	ID     string `json:"id"`
	Payee  string `json:"payee_name"`
	Amount int64  `json:"amount"`
	Memo   string `json:"memo"`
}

func TestOutputJSON(t *testing.T) {
	t.Run("single struct", func(t *testing.T) {
		var buf bytes.Buffer
		f := New(&buf, WithFormat(FormatJSON))
		tx := testTransaction{ID: "tx1", Payee: "Store", Amount: 50000, Memo: "groceries"}
		if err := f.Output(tx); err != nil {
			t.Fatal(err)
		}

		var result map[string]interface{}
		if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
			t.Fatalf("invalid JSON: %v\noutput: %s", err, buf.String())
		}
		if _, ok := result["data"]; !ok {
			t.Error("expected 'data' envelope")
		}
	})

	t.Run("slice of structs", func(t *testing.T) {
		var buf bytes.Buffer
		f := New(&buf, WithFormat(FormatJSON))
		txs := []testTransaction{
			{ID: "tx1", Amount: 1000},
			{ID: "tx2", Amount: 2000},
		}
		if err := f.Output(txs); err != nil {
			t.Fatal(err)
		}

		var result map[string]interface{}
		json.Unmarshal(buf.Bytes(), &result)
		data, ok := result["data"].([]interface{})
		if !ok {
			t.Fatalf("expected data to be array, got %T", result["data"])
		}
		if len(data) != 2 {
			t.Errorf("expected 2 items, got %d", len(data))
		}
	})

	t.Run("with meta", func(t *testing.T) {
		var buf bytes.Buffer
		f := New(&buf, WithFormat(FormatJSON))
		meta := map[string]interface{}{"server_knowledge": 42}
		if err := f.OutputWithMeta("hello", meta); err != nil {
			t.Fatal(err)
		}

		var result map[string]interface{}
		json.Unmarshal(buf.Bytes(), &result)
		if result["server_knowledge"] != float64(42) {
			t.Errorf("expected server_knowledge=42, got %v", result["server_knowledge"])
		}
	})

	t.Run("pretty printed", func(t *testing.T) {
		var buf bytes.Buffer
		f := New(&buf, WithFormat(FormatJSON))
		f.Output(map[string]string{"a": "b"})
		if !strings.Contains(buf.String(), "\n") {
			t.Error("expected indented/pretty JSON")
		}
	})
}

func TestOutputTable(t *testing.T) {
	t.Run("basic table", func(t *testing.T) {
		var buf bytes.Buffer
		f := New(&buf, WithFormat(FormatTable), WithNoColor(true))
		txs := []testTransaction{
			{ID: "tx1", Payee: "Store", Amount: 50000, Memo: "groceries"},
			{ID: "tx2", Payee: "Rent", Amount: -100000, Memo: "monthly"},
		}
		if err := f.Output(txs); err != nil {
			t.Fatal(err)
		}

		out := buf.String()
		// Should have header row.
		if !strings.Contains(out, "id") {
			t.Error("expected 'id' column header")
		}
		// Should have data.
		if !strings.Contains(out, "tx1") {
			t.Error("expected 'tx1' in output")
		}
	})

	t.Run("human amounts", func(t *testing.T) {
		var buf bytes.Buffer
		f := New(&buf, WithFormat(FormatTable), WithNoColor(true), WithHumanAmounts(true))
		tx := testTransaction{ID: "tx1", Amount: 50000}
		if err := f.Output(tx); err != nil {
			t.Fatal(err)
		}

		out := buf.String()
		if !strings.Contains(out, "$50.00") {
			t.Errorf("expected $50.00 in output, got:\n%s", out)
		}
	})

	t.Run("color for negative amounts", func(t *testing.T) {
		var buf bytes.Buffer
		f := New(&buf, WithFormat(FormatTable), WithNoColor(false), WithHumanAmounts(true))
		tx := testTransaction{ID: "tx1", Amount: -50000}
		f.Output(tx)
		out := buf.String()
		// Red color escape.
		if !strings.Contains(out, "\033[31m") {
			t.Errorf("expected red color for negative, got:\n%s", out)
		}
	})

	t.Run("truncate long memo", func(t *testing.T) {
		var buf bytes.Buffer
		f := New(&buf, WithFormat(FormatTable), WithNoColor(true))
		longMemo := strings.Repeat("x", 60)
		tx := testTransaction{ID: "tx1", Memo: longMemo}
		f.Output(tx)
		out := buf.String()
		if strings.Contains(out, longMemo) {
			t.Error("expected memo to be truncated")
		}
		if !strings.Contains(out, "...") {
			t.Error("expected '...' in truncated memo")
		}
	})

	t.Run("separator row", func(t *testing.T) {
		var buf bytes.Buffer
		f := New(&buf, WithFormat(FormatTable), WithNoColor(true))
		tx := testTransaction{ID: "tx1"}
		f.Output(tx)
		out := buf.String()
		lines := strings.Split(out, "\n")
		if len(lines) < 3 {
			t.Fatalf("expected at least 3 lines (header, sep, data), got %d", len(lines))
		}
		// Second line should be dashes.
		if !strings.Contains(lines[1], "--") {
			t.Errorf("expected separator line with dashes, got: %s", lines[1])
		}
	})
}

func TestOutputCSV(t *testing.T) {
	t.Run("basic csv", func(t *testing.T) {
		var buf bytes.Buffer
		f := New(&buf, WithFormat(FormatCSV))
		txs := []testTransaction{
			{ID: "tx1", Payee: "Store", Amount: 50000, Memo: "groceries"},
			{ID: "tx2", Payee: "Rent", Amount: -100000, Memo: "monthly"},
		}
		if err := f.Output(txs); err != nil {
			t.Fatal(err)
		}

		out := buf.String()
		lines := strings.Split(strings.TrimSpace(out), "\n")
		if len(lines) != 3 {
			t.Fatalf("expected 3 lines (header + 2 data), got %d", len(lines))
		}
	})

	t.Run("raw milliunits in csv", func(t *testing.T) {
		var buf bytes.Buffer
		f := New(&buf, WithFormat(FormatCSV), WithHumanAmounts(true))
		tx := testTransaction{ID: "tx1", Amount: 50000}
		f.Output(tx)
		out := buf.String()
		// CSV always uses raw values.
		if strings.Contains(out, "$") {
			t.Error("CSV should use raw values, not currency formatted")
		}
		if !strings.Contains(out, "50000") {
			t.Errorf("expected raw milliunit 50000, got:\n%s", out)
		}
	})

	t.Run("header row", func(t *testing.T) {
		var buf bytes.Buffer
		f := New(&buf, WithFormat(FormatCSV))
		tx := testTransaction{ID: "tx1"}
		f.Output(tx)
		out := buf.String()
		lines := strings.Split(strings.TrimSpace(out), "\n")
		// Header line should contain field names.
		if !strings.Contains(lines[0], "id") {
			t.Errorf("expected 'id' in header, got: %s", lines[0])
		}
	})
}

func TestFieldFiltering(t *testing.T) {
	t.Run("json with fields", func(t *testing.T) {
		var buf bytes.Buffer
		f := New(&buf, WithFormat(FormatJSON), WithFields([]string{"id", "amount"}))
		tx := testTransaction{ID: "tx1", Payee: "Store", Amount: 50000, Memo: "groceries"}
		if err := f.Output(tx); err != nil {
			t.Fatal(err)
		}

		var result map[string]interface{}
		json.Unmarshal(buf.Bytes(), &result)
		data, ok := result["data"].(map[string]interface{})
		if !ok {
			t.Fatalf("expected data to be object, got %T", result["data"])
		}
		if len(data) != 2 {
			t.Errorf("expected 2 fields, got %d: %v", len(data), data)
		}
		if _, ok := data["payee_name"]; ok {
			t.Error("payee_name should be filtered out")
		}
	})

	t.Run("table with fields", func(t *testing.T) {
		var buf bytes.Buffer
		f := New(&buf, WithFormat(FormatTable), WithFields([]string{"id"}), WithNoColor(true))
		tx := testTransaction{ID: "tx1", Payee: "Store", Amount: 50000}
		f.Output(tx)
		out := buf.String()
		if strings.Contains(out, "payee_name") {
			t.Error("payee_name should be filtered out")
		}
		if strings.Contains(out, "amount") {
			t.Error("amount should be filtered out")
		}
	})

	t.Run("csv with fields", func(t *testing.T) {
		var buf bytes.Buffer
		f := New(&buf, WithFormat(FormatCSV), WithFields([]string{"id", "amount"}))
		txs := []testTransaction{{ID: "tx1", Amount: 1000}}
		f.Output(txs)
		out := buf.String()
		lines := strings.Split(strings.TrimSpace(out), "\n")
		// Header should only have the filtered fields.
		if strings.Contains(lines[0], "payee_name") {
			t.Error("expected payee_name to be filtered out")
		}
	})
}

func TestErrorOutput(t *testing.T) {
	var buf bytes.Buffer
	f := New(&buf, WithFormat(FormatJSON))
	err := errors.New("something went wrong")
	if e := f.Error(err); e != nil {
		t.Fatal(e)
	}

	var result map[string]interface{}
	json.Unmarshal(buf.Bytes(), &result)
	if result["error"] != "something went wrong" {
		t.Errorf("expected error message, got %v", result["error"])
	}
}

func TestUnsupportedFormat(t *testing.T) {
	var buf bytes.Buffer
	f := New(&buf, WithFormat("xml"))
	err := f.Output("test")
	if err == nil {
		t.Error("expected error for unsupported format")
	}
}

// --- NDJSON tests ---

func TestNDJSONOutput_Slice(t *testing.T) {
	type item struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	data := []item{
		{ID: "1", Name: "Alice"},
		{ID: "2", Name: "Bob"},
		{ID: "3", Name: "Charlie"},
	}

	var buf bytes.Buffer
	f := New(&buf, WithFormat(FormatNDJSON))
	if err := f.Output(data); err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d: %q", len(lines), buf.String())
	}

	// Each line should be valid JSON.
	for i, line := range lines {
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Errorf("line %d: invalid JSON: %v", i, err)
		}
	}

	// Verify first and last records.
	if !strings.Contains(lines[0], `"Alice"`) {
		t.Errorf("first line should contain Alice: %s", lines[0])
	}
	if !strings.Contains(lines[2], `"Charlie"`) {
		t.Errorf("last line should contain Charlie: %s", lines[2])
	}
}

func TestNDJSONOutput_Single(t *testing.T) {
	type item struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	data := item{ID: "1", Name: "Solo"}

	var buf bytes.Buffer
	f := New(&buf, WithFormat(FormatNDJSON))
	if err := f.Output(data); err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected 1 line, got %d", len(lines))
	}

	var m map[string]interface{}
	if err := json.Unmarshal([]byte(lines[0]), &m); err != nil {
		t.Fatal(err)
	}
	if m["name"] != "Solo" {
		t.Errorf("expected name=Solo, got %v", m["name"])
	}
}

func TestNDJSONOutput_WithFields(t *testing.T) {
	type item struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Amount int    `json:"amount"`
	}
	data := []item{
		{ID: "1", Name: "Alice", Amount: 100},
		{ID: "2", Name: "Bob", Amount: 200},
	}

	var buf bytes.Buffer
	f := New(&buf, WithFormat(FormatNDJSON), WithFields([]string{"id", "name"}))
	if err := f.Output(data); err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}

	// Verify amount is filtered out.
	for i, line := range lines {
		var m map[string]interface{}
		json.Unmarshal([]byte(line), &m)
		if _, ok := m["amount"]; ok {
			t.Errorf("line %d: amount should be filtered out", i)
		}
		if _, ok := m["id"]; !ok {
			t.Errorf("line %d: id should be present", i)
		}
	}
}

func TestNDJSONOutput_EmptySlice(t *testing.T) {
	type item struct {
		ID string `json:"id"`
	}
	data := []item{}

	var buf bytes.Buffer
	f := New(&buf, WithFormat(FormatNDJSON))
	if err := f.Output(data); err != nil {
		t.Fatal(err)
	}

	if buf.String() != "" {
		t.Errorf("expected empty output for empty slice, got %q", buf.String())
	}
}

func TestNDJSONOutput_NoEnvelope(t *testing.T) {
	type item struct {
		ID string `json:"id"`
	}
	data := []item{{ID: "1"}}

	var buf bytes.Buffer
	f := New(&buf, WithFormat(FormatNDJSON))
	if err := f.OutputWithMeta(data, map[string]interface{}{"server_knowledge": 42}); err != nil {
		t.Fatal(err)
	}

	// NDJSON should NOT include metadata envelope.
	output := buf.String()
	if strings.Contains(output, "server_knowledge") {
		t.Error("NDJSON should not include metadata envelope")
	}
	if strings.Contains(output, "data") {
		t.Error("NDJSON should not wrap in data envelope")
	}
}
