// Package config manages nab's persistent configuration.
//
// Configuration is loaded from ~/.config/nab/config.toml (or the platform-
// appropriate user config directory). Environment variables take precedence
// over file values; YNAB_ACCESS_TOKEN is the canonical way to supply a token
// without writing it to disk.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config holds the user's nab settings.
type Config struct {
	// AccessToken is the YNAB personal-access token.
	AccessToken string `mapstructure:"access_token" toml:"access_token"`

	// DefaultBudget is the budget ID used when --budget is not supplied.
	// The special value "last-used" (the YNAB API default) targets the
	// most recently accessed budget.
	DefaultBudget string `mapstructure:"default_budget" toml:"default_budget"`

	// DefaultOutput is the output format used when --output is not supplied.
	// Valid values: json, table, csv.
	DefaultOutput string `mapstructure:"default_output" toml:"default_output"`
}

// configFileName is the base name (without extension) of the config file.
const configFileName = "config"

// GetConfigDir returns the nab configuration directory, creating it if
// necessary. It uses the platform's conventional user config location
// (e.g. ~/.config/nab on Linux).
func GetConfigDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("determine config directory: %w", err)
	}
	dir := filepath.Join(base, "nab")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create config directory: %w", err)
	}
	return dir, nil
}

// Load reads the configuration from disk and overlays environment variables.
// Missing files are not an error; a zero-valued Config is returned instead.
func Load() (*Config, error) {
	v := viper.New()

	// Defaults.
	v.SetDefault("default_budget", "last-used")
	v.SetDefault("default_output", "json")

	// Config file location.
	dir, err := GetConfigDir()
	if err == nil {
		v.AddConfigPath(dir)
	}
	v.SetConfigName(configFileName)
	v.SetConfigType("toml")

	// Env overrides. YNAB_ACCESS_TOKEN takes priority over the file value.
	_ = v.BindEnv("access_token", "YNAB_ACCESS_TOKEN")
	_ = v.BindEnv("default_budget", "NAB_BUDGET")
	_ = v.BindEnv("default_output", "NAB_OUTPUT")

	if err := v.ReadInConfig(); err != nil {
		// A missing config file is perfectly normal.
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return &cfg, nil
}

// Save writes cfg to the config file, creating the directory if needed.
func Save(cfg *Config) error {
	dir, err := GetConfigDir()
	if err != nil {
		return err
	}

	v := viper.New()
	v.Set("access_token", cfg.AccessToken)
	v.Set("default_budget", cfg.DefaultBudget)
	v.Set("default_output", cfg.DefaultOutput)

	path := filepath.Join(dir, configFileName+".toml")
	return v.WriteConfigAs(path)
}

// GetToken returns the YNAB access token. It checks (in order):
//  1. YNAB_ACCESS_TOKEN environment variable
//  2. access_token in the config file
//
// An empty string is returned if neither source provides a token.
func GetToken() string {
	// Env var takes unconditional priority.
	if tok := os.Getenv("YNAB_ACCESS_TOKEN"); tok != "" {
		return tok
	}

	cfg, err := Load()
	if err != nil {
		return ""
	}
	return cfg.AccessToken
}
