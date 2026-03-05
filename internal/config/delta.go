package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// DeltaData holds server_knowledge values per resource for a budget.
// Each resource ("transactions", "categories", etc.) stores the last
// server_knowledge value returned by the YNAB API, enabling efficient
// delta requests via the --since-last flag.
type DeltaData struct {
	ServerKnowledge map[string]int64 `json:"server_knowledge"`
}

// deltaDir returns the directory for storing delta state files.
func deltaDir() (string, error) {
	dir, err := GetConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "delta"), nil
}

// deltaPath returns the path to the delta file for a budget.
func deltaPath(budgetID string) (string, error) {
	dir, err := deltaDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, budgetID+".json"), nil
}

// LoadDelta loads delta data for a budget. If no delta file exists,
// returns an empty DeltaData (not an error).
func LoadDelta(budgetID string) (*DeltaData, error) {
	path, err := deltaPath(budgetID)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &DeltaData{ServerKnowledge: map[string]int64{}}, nil
		}
		return nil, fmt.Errorf("reading delta: %w", err)
	}

	var d DeltaData
	if err := json.Unmarshal(data, &d); err != nil {
		return nil, fmt.Errorf("parsing delta: %w", err)
	}
	if d.ServerKnowledge == nil {
		d.ServerKnowledge = map[string]int64{}
	}
	return &d, nil
}

// SaveDelta saves delta data for a budget.
func SaveDelta(budgetID string, d *DeltaData) error {
	dir, err := deltaDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("creating delta dir: %w", err)
	}

	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling delta: %w", err)
	}

	path, err := deltaPath(budgetID)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// GetServerKnowledge returns the stored server_knowledge for a budget+resource.
// Returns 0 if no value has been stored.
func GetServerKnowledge(budgetID, resource string) (int64, error) {
	d, err := LoadDelta(budgetID)
	if err != nil {
		return 0, err
	}
	return d.ServerKnowledge[resource], nil
}

// SaveServerKnowledge stores server_knowledge for a budget+resource.
func SaveServerKnowledge(budgetID, resource string, sk int64) error {
	d, err := LoadDelta(budgetID)
	if err != nil {
		return err
	}
	d.ServerKnowledge[resource] = sk
	return SaveDelta(budgetID, d)
}
