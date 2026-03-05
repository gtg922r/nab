package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// withTempHome overrides HOME (and XDG_CONFIG_HOME) so that config files are
// written to an isolated temp directory. It returns the temp config dir.
func withTempHome(t *testing.T) string {
	t.Helper()
	tmp := t.TempDir()
	t.Setenv("HOME", tmp)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, ".config"))
	return filepath.Join(tmp, ".config", "nab")
}

func TestLoad_Defaults(t *testing.T) {
	_ = withTempHome(t)
	// Clear any env vars that would interfere.
	t.Setenv("YNAB_ACCESS_TOKEN", "")
	t.Setenv("NAB_BUDGET", "")
	t.Setenv("NAB_OUTPUT", "")

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "", cfg.AccessToken, "token should be empty with no config")
	assert.Equal(t, "last-used", cfg.DefaultBudget)
	assert.Equal(t, "json", cfg.DefaultOutput)
}

func TestLoad_FromFile(t *testing.T) {
	cfgDir := withTempHome(t)
	t.Setenv("YNAB_ACCESS_TOKEN", "")
	t.Setenv("NAB_BUDGET", "")
	t.Setenv("NAB_OUTPUT", "")

	// Write a config file.
	require.NoError(t, os.MkdirAll(cfgDir, 0o700))
	content := []byte("access_token = \"file-tok-123\"\ndefault_budget = \"abc-def\"\ndefault_output = \"table\"\n")
	require.NoError(t, os.WriteFile(filepath.Join(cfgDir, "config.toml"), content, 0o600))

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "file-tok-123", cfg.AccessToken)
	assert.Equal(t, "abc-def", cfg.DefaultBudget)
	assert.Equal(t, "table", cfg.DefaultOutput)
}

func TestLoad_EnvOverridesFile(t *testing.T) {
	cfgDir := withTempHome(t)

	// Write a config file with a token.
	require.NoError(t, os.MkdirAll(cfgDir, 0o700))
	content := []byte("access_token = \"file-token\"\ndefault_budget = \"file-budget\"\ndefault_output = \"csv\"\n")
	require.NoError(t, os.WriteFile(filepath.Join(cfgDir, "config.toml"), content, 0o600))

	// Set env vars that should win.
	t.Setenv("YNAB_ACCESS_TOKEN", "env-token")
	t.Setenv("NAB_BUDGET", "env-budget")
	t.Setenv("NAB_OUTPUT", "json")

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "env-token", cfg.AccessToken, "env should override file")
	assert.Equal(t, "env-budget", cfg.DefaultBudget, "NAB_BUDGET should override file")
	assert.Equal(t, "json", cfg.DefaultOutput, "NAB_OUTPUT should override file")
}

func TestSaveAndLoad(t *testing.T) {
	_ = withTempHome(t)
	t.Setenv("YNAB_ACCESS_TOKEN", "")
	t.Setenv("NAB_BUDGET", "")
	t.Setenv("NAB_OUTPUT", "")

	orig := &Config{
		AccessToken:   "round-trip-tok",
		DefaultBudget: "my-budget-id",
		DefaultOutput: "csv",
	}
	require.NoError(t, Save(orig))

	loaded, err := Load()
	require.NoError(t, err)

	assert.Equal(t, orig.AccessToken, loaded.AccessToken)
	assert.Equal(t, orig.DefaultBudget, loaded.DefaultBudget)
	assert.Equal(t, orig.DefaultOutput, loaded.DefaultOutput)
}

func TestGetToken_EnvPriority(t *testing.T) {
	_ = withTempHome(t)
	t.Setenv("YNAB_ACCESS_TOKEN", "env-wins")

	assert.Equal(t, "env-wins", GetToken())
}

func TestGetToken_FallsBackToFile(t *testing.T) {
	cfgDir := withTempHome(t)
	t.Setenv("YNAB_ACCESS_TOKEN", "")
	t.Setenv("NAB_BUDGET", "")
	t.Setenv("NAB_OUTPUT", "")

	require.NoError(t, os.MkdirAll(cfgDir, 0o700))
	content := []byte("access_token = \"file-fallback\"\n")
	require.NoError(t, os.WriteFile(filepath.Join(cfgDir, "config.toml"), content, 0o600))

	assert.Equal(t, "file-fallback", GetToken())
}

func TestGetToken_EmptyWhenNothingSet(t *testing.T) {
	_ = withTempHome(t)
	t.Setenv("YNAB_ACCESS_TOKEN", "")

	assert.Equal(t, "", GetToken())
}

func TestGetConfigDir_CreatesDirectory(t *testing.T) {
	_ = withTempHome(t)

	dir, err := GetConfigDir()
	require.NoError(t, err)

	info, err := os.Stat(dir)
	require.NoError(t, err)
	assert.True(t, info.IsDir())
}
