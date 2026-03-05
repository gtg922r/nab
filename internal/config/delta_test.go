package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDelta_LoadMissing(t *testing.T) {
	// Override config dir to a temp directory.
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	d, err := LoadDelta("nonexistent-budget")
	if err != nil {
		t.Fatalf("LoadDelta should not error for missing file: %v", err)
	}
	if d == nil {
		t.Fatal("LoadDelta returned nil")
	}
	if len(d.ServerKnowledge) != 0 {
		t.Errorf("expected empty server_knowledge, got %v", d.ServerKnowledge)
	}
}

func TestDelta_SaveAndLoad(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	budgetID := "test-budget-123"

	// Save a value.
	err := SaveServerKnowledge(budgetID, "transactions", 42)
	if err != nil {
		t.Fatalf("SaveServerKnowledge: %v", err)
	}

	// Read it back.
	sk, err := GetServerKnowledge(budgetID, "transactions")
	if err != nil {
		t.Fatalf("GetServerKnowledge: %v", err)
	}
	if sk != 42 {
		t.Errorf("expected 42, got %d", sk)
	}

	// Unknown resource returns 0.
	sk, err = GetServerKnowledge(budgetID, "unknown")
	if err != nil {
		t.Fatalf("GetServerKnowledge for unknown: %v", err)
	}
	if sk != 0 {
		t.Errorf("expected 0 for unknown resource, got %d", sk)
	}
}

func TestDelta_MultipleResources(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	budgetID := "multi-resource-budget"

	// Save values for multiple resources.
	if err := SaveServerKnowledge(budgetID, "transactions", 100); err != nil {
		t.Fatal(err)
	}
	if err := SaveServerKnowledge(budgetID, "categories", 200); err != nil {
		t.Fatal(err)
	}
	if err := SaveServerKnowledge(budgetID, "scheduled_transactions", 300); err != nil {
		t.Fatal(err)
	}

	// All values should be independent.
	d, err := LoadDelta(budgetID)
	if err != nil {
		t.Fatal(err)
	}
	if d.ServerKnowledge["transactions"] != 100 {
		t.Errorf("transactions: got %d, want 100", d.ServerKnowledge["transactions"])
	}
	if d.ServerKnowledge["categories"] != 200 {
		t.Errorf("categories: got %d, want 200", d.ServerKnowledge["categories"])
	}
	if d.ServerKnowledge["scheduled_transactions"] != 300 {
		t.Errorf("scheduled: got %d, want 300", d.ServerKnowledge["scheduled_transactions"])
	}
}

func TestDelta_CorruptFile(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	// Create a corrupt delta file.
	dir := filepath.Join(tmp, "nab", "delta")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "corrupt.json"), []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := LoadDelta("corrupt")
	if err == nil {
		t.Error("expected error for corrupt delta file")
	}
}

func TestDelta_Overwrite(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", tmp)

	budgetID := "overwrite-test"

	// Save initial value.
	if err := SaveServerKnowledge(budgetID, "transactions", 10); err != nil {
		t.Fatal(err)
	}

	// Overwrite with new value.
	if err := SaveServerKnowledge(budgetID, "transactions", 50); err != nil {
		t.Fatal(err)
	}

	sk, err := GetServerKnowledge(budgetID, "transactions")
	if err != nil {
		t.Fatal(err)
	}
	if sk != 50 {
		t.Errorf("expected 50 after overwrite, got %d", sk)
	}
}
