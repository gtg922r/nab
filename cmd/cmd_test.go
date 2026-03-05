package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// resetFlags recursively resets all flags on cmd and its children so that
// prior test invocations don't leak state (e.g. a previous --help run
// leaving the help flag set, or --account persisting its Changed status).
func resetFlags(cmd *cobra.Command) {
	cmd.Flags().VisitAll(func(f *pflag.Flag) {
		_ = f.Value.Set(f.DefValue)
		f.Changed = false
	})
	for _, child := range cmd.Commands() {
		resetFlags(child)
	}
}

// executeCommand runs the global rootCmd with the given arguments, capturing
// combined stdout+stderr output. It resets the args and flags afterwards.
func executeCommand(args ...string) (string, error) {
	buf := new(bytes.Buffer)
	rootCmd.SetOut(buf)
	rootCmd.SetErr(buf)
	rootCmd.SetArgs(args)

	err := rootCmd.Execute()

	// Reset for next invocation.
	rootCmd.SetOut(nil)
	rootCmd.SetErr(nil)
	rootCmd.SetArgs(nil)
	resetFlags(rootCmd)

	return buf.String(), err
}

// ---------------------------------------------------------------------------
// 1. Command structure – verify all expected commands are registered
// ---------------------------------------------------------------------------

func TestCommandStructure_TopLevel(t *testing.T) {
	topLevel := map[string]bool{}
	for _, c := range rootCmd.Commands() {
		topLevel[c.Name()] = true
	}

	expected := []string{
		"version", "budget", "account", "category", "transaction",
		"payee", "month", "scheduled", "schema", "auth", "config",
	}
	for _, name := range expected {
		assert.True(t, topLevel[name], "expected top-level command %q", name)
	}
}

func findSubcommand(parent *cobra.Command, name string) *cobra.Command {
	for _, c := range parent.Commands() {
		if c.Name() == name {
			return c
		}
	}
	return nil
}

func TestCommandStructure_BudgetSubcommands(t *testing.T) {
	budget := findSubcommand(rootCmd, "budget")
	require.NotNil(t, budget)

	for _, sub := range []string{"list", "get", "settings"} {
		assert.NotNil(t, findSubcommand(budget, sub), "budget should have %q subcommand", sub)
	}
}

func TestCommandStructure_TransactionSubcommands(t *testing.T) {
	txn := findSubcommand(rootCmd, "transaction")
	require.NotNil(t, txn)

	for _, sub := range []string{"list", "get", "create", "update", "delete", "import"} {
		assert.NotNil(t, findSubcommand(txn, sub), "transaction should have %q subcommand", sub)
	}
}

func TestCommandStructure_AccountSubcommands(t *testing.T) {
	acc := findSubcommand(rootCmd, "account")
	require.NotNil(t, acc)

	for _, sub := range []string{"list", "get", "create"} {
		assert.NotNil(t, findSubcommand(acc, sub), "account should have %q subcommand", sub)
	}
}

func TestCommandStructure_CategorySubcommands(t *testing.T) {
	cat := findSubcommand(rootCmd, "category")
	require.NotNil(t, cat)

	for _, sub := range []string{"list", "get", "create", "update", "budget"} {
		assert.NotNil(t, findSubcommand(cat, sub), "category should have %q subcommand", sub)
	}
}

func TestCommandStructure_PayeeSubcommands(t *testing.T) {
	p := findSubcommand(rootCmd, "payee")
	require.NotNil(t, p)

	for _, sub := range []string{"list", "get", "update"} {
		assert.NotNil(t, findSubcommand(p, sub), "payee should have %q subcommand", sub)
	}
}

func TestCommandStructure_MonthSubcommands(t *testing.T) {
	m := findSubcommand(rootCmd, "month")
	require.NotNil(t, m)

	for _, sub := range []string{"list", "get"} {
		assert.NotNil(t, findSubcommand(m, sub), "month should have %q subcommand", sub)
	}
}

func TestCommandStructure_ScheduledSubcommands(t *testing.T) {
	s := findSubcommand(rootCmd, "scheduled")
	require.NotNil(t, s)

	for _, sub := range []string{"list", "get", "create", "update", "delete"} {
		assert.NotNil(t, findSubcommand(s, sub), "scheduled should have %q subcommand", sub)
	}
}

func TestCommandStructure_SchemaSubcommands(t *testing.T) {
	s := findSubcommand(rootCmd, "schema")
	require.NotNil(t, s)

	assert.NotNil(t, findSubcommand(s, "list"), "schema should have 'list' subcommand")
}

func TestCommandStructure_AuthSubcommands(t *testing.T) {
	a := findSubcommand(rootCmd, "auth")
	require.NotNil(t, a)

	for _, sub := range []string{"setup", "status"} {
		assert.NotNil(t, findSubcommand(a, sub), "auth should have %q subcommand", sub)
	}
}

func TestCommandStructure_ConfigSubcommands(t *testing.T) {
	c := findSubcommand(rootCmd, "config")
	require.NotNil(t, c)

	for _, sub := range []string{"show", "set"} {
		assert.NotNil(t, findSubcommand(c, sub), "config should have %q subcommand", sub)
	}
}

// ---------------------------------------------------------------------------
// 2. Schema commands produce valid output
// ---------------------------------------------------------------------------

func TestSchemaList(t *testing.T) {
	out, err := executeCommand("schema", "list")
	require.NoError(t, err)

	// Should list known resource names.
	for _, name := range []string{"budget", "account", "category", "transaction", "payee", "month"} {
		assert.Contains(t, out, name, "schema list should include %q", name)
	}
}

func TestSchemaListTable(t *testing.T) {
	out, err := executeCommand("schema", "list", "-o", "table")
	require.NoError(t, err)
	assert.Contains(t, out, "RESOURCE")
	assert.Contains(t, out, "DESCRIPTION")
}

func TestSchemaShowTransaction(t *testing.T) {
	out, err := executeCommand("schema", "transaction", "-o", "json")
	require.NoError(t, err)

	// JSON output should contain the schema fields.
	assert.Contains(t, out, "transaction")
	assert.Contains(t, out, "fields")
	assert.Contains(t, out, "endpoints")
}

func TestSchemaShowAccount(t *testing.T) {
	out, err := executeCommand("schema", "account", "-o", "json")
	require.NoError(t, err)
	assert.Contains(t, out, "account")
}

func TestSchemaShowBudget(t *testing.T) {
	out, err := executeCommand("schema", "budget", "-o", "json")
	require.NoError(t, err)
	assert.Contains(t, out, "budget")
}

func TestSchemaShowUnknown(t *testing.T) {
	_, err := executeCommand("schema", "nonexistent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown schema")
}

// Bare "nab schema" with no args should behave like "nab schema list".
func TestSchemaBareCommand(t *testing.T) {
	out, err := executeCommand("schema")
	require.NoError(t, err)
	assert.Contains(t, out, "budget")
	assert.Contains(t, out, "transaction")
}

// ---------------------------------------------------------------------------
// 3. Config show
// ---------------------------------------------------------------------------

func TestConfigShow(t *testing.T) {
	// Unset token env to get a clean run.
	t.Setenv("YNAB_ACCESS_TOKEN", "")

	out, err := executeCommand("config", "show")
	require.NoError(t, err)

	// Should contain the config keys.
	assert.Contains(t, out, "access_token")
	assert.Contains(t, out, "default_budget")
	assert.Contains(t, out, "default_output")
}

func TestConfigShowTable(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "")

	out, err := executeCommand("config", "show", "-o", "table")
	require.NoError(t, err)
	assert.Contains(t, out, "KEY")
	assert.Contains(t, out, "VALUE")
}

// ---------------------------------------------------------------------------
// 4. Version
// ---------------------------------------------------------------------------

func TestVersionCommand(t *testing.T) {
	out, err := executeCommand("version")
	require.NoError(t, err)
	assert.Contains(t, out, "nab")
	// Should contain the build metadata markers.
	assert.Contains(t, out, "commit:")
	assert.Contains(t, out, "built:")
}

func TestVersionFlag(t *testing.T) {
	out, err := executeCommand("--version")
	require.NoError(t, err)
	assert.Contains(t, out, "nab")
}

// ---------------------------------------------------------------------------
// 5. --help on root and subcommands
// ---------------------------------------------------------------------------

func TestRootHelp(t *testing.T) {
	out, err := executeCommand("--help")
	require.NoError(t, err)
	assert.Contains(t, out, "nab")
	assert.Contains(t, out, "YNAB")
	assert.Contains(t, out, "Available Commands")
}

func TestBudgetHelp(t *testing.T) {
	out, err := executeCommand("budget", "--help")
	require.NoError(t, err)
	assert.Contains(t, out, "budget")
	assert.Contains(t, out, "list")
}

func TestTransactionHelp(t *testing.T) {
	out, err := executeCommand("transaction", "--help")
	require.NoError(t, err)
	assert.Contains(t, out, "transaction")
	assert.Contains(t, out, "create")
	assert.Contains(t, out, "delete")
}

func TestAccountHelp(t *testing.T) {
	out, err := executeCommand("account", "--help")
	require.NoError(t, err)
	assert.Contains(t, out, "account")
	assert.Contains(t, out, "list")
}

func TestCategoryHelp(t *testing.T) {
	out, err := executeCommand("category", "--help")
	require.NoError(t, err)
	assert.Contains(t, out, "category")
}

func TestPayeeHelp(t *testing.T) {
	out, err := executeCommand("payee", "--help")
	require.NoError(t, err)
	assert.Contains(t, out, "payee")
}

func TestMonthHelp(t *testing.T) {
	out, err := executeCommand("month", "--help")
	require.NoError(t, err)
	assert.Contains(t, out, "month")
}

func TestScheduledHelp(t *testing.T) {
	out, err := executeCommand("scheduled", "--help")
	require.NoError(t, err)
	assert.Contains(t, out, "scheduled")
}

func TestSchemaHelp(t *testing.T) {
	out, err := executeCommand("schema", "--help")
	require.NoError(t, err)
	assert.Contains(t, out, "schema")
}

func TestAuthHelp(t *testing.T) {
	out, err := executeCommand("auth", "--help")
	require.NoError(t, err)
	assert.Contains(t, out, "auth")
	assert.Contains(t, out, "setup")
	assert.Contains(t, out, "status")
}

func TestConfigHelp(t *testing.T) {
	out, err := executeCommand("config", "--help")
	require.NoError(t, err)
	assert.Contains(t, out, "config")
	assert.Contains(t, out, "show")
	assert.Contains(t, out, "set")
}

func TestTransactionCreateHelp(t *testing.T) {
	out, err := executeCommand("transaction", "create", "--help")
	require.NoError(t, err)
	assert.Contains(t, out, "--json")
	assert.Contains(t, out, "--account")
	assert.Contains(t, out, "--amount")
}

// ---------------------------------------------------------------------------
// 6. Validation – invalid inputs are rejected
// ---------------------------------------------------------------------------

func TestBudgetGet_InvalidUUID(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	_, err := executeCommand("budget", "get", "not-a-valid-uuid")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid budget ID")
}

func TestBudgetGet_LastUsedAccepted(t *testing.T) {
	// "last-used" should pass validation (fails on API call, not validation).
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	_, err := executeCommand("budget", "get", "last-used")
	// It will fail on the HTTP request, not on UUID validation.
	if err != nil {
		assert.NotContains(t, err.Error(), "invalid budget ID")
	}
}

func TestTransactionGet_InvalidID(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	// Use a path-separator character that ResourceID rejects.
	_, err := executeCommand("transaction", "get", "has/slash")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid transaction ID")
}

func TestTransactionGet_RequiresArg(t *testing.T) {
	_, err := executeCommand("transaction", "get")
	assert.Error(t, err)
	// cobra enforces ExactArgs(1)
	assert.Contains(t, err.Error(), "accepts 1 arg")
}

func TestTransactionCreate_RequiresAccountID(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	_, err := executeCommand("transaction", "create",
		"-o", "json",
		"--date", "2024-01-15", "--amount", "-50.00")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "account_id is required")
}

func TestTransactionCreate_RequiresDate(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	_, err := executeCommand("transaction", "create",
		"-o", "json",
		"--account", "12345678-1234-1234-1234-123456789abc",
		"--amount", "-50.00")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "date is required")
}

func TestTransactionCreate_InvalidDate(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	_, err := executeCommand("transaction", "create",
		"--account", "12345678-1234-1234-1234-123456789abc",
		"--date", "not-a-date",
		"--amount", "-50.00")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid date")
}

func TestTransactionCreate_InvalidAccountID(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	// ResourceID rejects path-separator chars; use one to trigger validation.
	_, err := executeCommand("transaction", "create",
		"--account", "has/slash",
		"--date", "2024-01-15",
		"--amount", "-50.00")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid account_id")
}

func TestTransactionCreate_InvalidJSON(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	_, err := executeCommand("transaction", "create",
		"--json", "{not valid json}")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid JSON")
}

func TestTransactionList_InvalidType(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	_, err := executeCommand("transaction", "list", "--type", "bogus")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid --type")
}

func TestTransactionList_InvalidSinceDate(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	_, err := executeCommand("transaction", "list", "--since", "yesterday")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid date")
}

func TestTransactionList_SinceLastMutualExclusion(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	_, err := executeCommand("transaction", "list", "--since", "2024-01-01", "--since-last")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "mutually exclusive")
}

func TestTransactionList_SinceLastWithAccountFilter(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	_, err := executeCommand("transaction", "list", "--since-last", "--account", "12345678-1234-1234-1234-123456789abc")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "--since-last cannot be combined")
}

func TestTransactionList_InvalidAccountFilter(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	_, err := executeCommand("transaction", "list", "--account", "has/slash")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid --account")
}

func TestTransactionDelete_InvalidID(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	// ResourceID rejects path-separator chars.
	_, err := executeCommand("transaction", "delete", "has/slash")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid transaction ID")
}

func TestAccountGet_InvalidID(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	_, err := executeCommand("account", "get", "not-a-uuid")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid account ID")
}

func TestCategoryGet_InvalidID(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	_, err := executeCommand("category", "get", "not-a-uuid")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid category ID")
}

func TestPayeeGet_InvalidID(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	_, err := executeCommand("payee", "get", "not-a-uuid")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid payee ID")
}

func TestMonthGet_InvalidDate(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	_, err := executeCommand("month", "get", "not-a-date")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid month")
}

func TestScheduledGet_InvalidID(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	_, err := executeCommand("scheduled", "get", "has?query")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid scheduled transaction ID")
}

func TestConfigSet_InvalidKey(t *testing.T) {
	_, err := executeCommand("config", "set", "bogus_key", "value")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unknown config key")
}

func TestConfigSet_InvalidOutputFormat(t *testing.T) {
	_, err := executeCommand("config", "set", "default_output", "xml")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid output format")
}

func TestConfigSet_RequiresArgs(t *testing.T) {
	_, err := executeCommand("config", "set", "access_token")
	assert.Error(t, err)
	// cobra enforces ExactArgs(2)
	assert.Contains(t, err.Error(), "accepts 2 arg")
}

// ---------------------------------------------------------------------------
// 7. Dry-run prevents API calls
// ---------------------------------------------------------------------------

func TestTransactionCreate_DryRun(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	out, err := executeCommand("transaction", "create",
		"--account", "12345678-1234-1234-1234-123456789abc",
		"--date", "2024-01-15",
		"--amount", "-50.00",
		"--payee", "Coffee Shop",
		"--dry-run")
	require.NoError(t, err)
	assert.Contains(t, out, "dry-run")
	assert.Contains(t, out, "POST")
	assert.Contains(t, out, "payload")
	// Verify the payload includes the values we set.
	assert.Contains(t, out, "12345678-1234-1234-1234-123456789abc")
	assert.Contains(t, out, "2024-01-15")
	assert.Contains(t, out, "Coffee Shop")
}

func TestTransactionUpdate_DryRun(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	out, err := executeCommand("transaction", "update",
		"12345678-1234-1234-1234-123456789abc",
		"--amount", "-75.00",
		"--memo", "Updated memo",
		"--dry-run")
	require.NoError(t, err)
	assert.Contains(t, out, "dry-run")
	assert.Contains(t, out, "PUT")
	assert.Contains(t, out, "Updated memo")
}

func TestTransactionDelete_DryRun(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	out, err := executeCommand("transaction", "delete",
		"12345678-1234-1234-1234-123456789abc",
		"--dry-run")
	require.NoError(t, err)
	assert.Contains(t, out, "dry-run")
	assert.Contains(t, out, "DELETE")
}

func TestTransactionImport_DryRun(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	out, err := executeCommand("transaction", "import", "--dry-run")
	require.NoError(t, err)
	assert.Contains(t, out, "dry-run")
	assert.Contains(t, out, "POST")
}

func TestScheduledCreate_DryRun(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	out, err := executeCommand("scheduled", "create",
		"--account", "12345678-1234-1234-1234-123456789abc",
		"--date", "2024-02-01",
		"--frequency", "monthly",
		"--amount", "-100.00",
		"--dry-run")
	require.NoError(t, err)
	assert.Contains(t, out, "dry-run")
	assert.Contains(t, out, "POST")
	assert.Contains(t, out, "monthly")
}

func TestScheduledUpdate_DryRun(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	out, err := executeCommand("scheduled", "update",
		"12345678-1234-1234-1234-123456789abc",
		"--amount", "-200.00",
		"--dry-run")
	require.NoError(t, err)
	assert.Contains(t, out, "dry-run")
	assert.Contains(t, out, "PUT")
}

func TestScheduledDelete_DryRun(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "fake-token")

	out, err := executeCommand("scheduled", "delete",
		"12345678-1234-1234-1234-123456789abc",
		"--dry-run")
	require.NoError(t, err)
	assert.Contains(t, out, "dry-run")
	assert.Contains(t, out, "DELETE")
}

func TestConfigSet_DryRun(t *testing.T) {
	out, err := executeCommand("config", "set", "default_output", "table", "--dry-run")
	require.NoError(t, err)
	assert.Contains(t, out, "dry-run")
	assert.Contains(t, out, "config set")
}

// ---------------------------------------------------------------------------
// Command aliases
// ---------------------------------------------------------------------------

func TestCommandAliases(t *testing.T) {
	tests := []struct {
		alias string
		help  string
	}{
		{"budgets", "budget"},
		{"txn", "transaction"},
		{"tx", "transaction"},
		{"accounts", "account"},
		{"acc", "account"},
		{"categories", "category"},
		{"cat", "category"},
		{"payees", "payee"},
		{"months", "month"},
		{"sched", "scheduled"},
	}

	for _, tt := range tests {
		t.Run(tt.alias, func(t *testing.T) {
			out, err := executeCommand(tt.alias, "--help")
			require.NoError(t, err)
			assert.Contains(t, strings.ToLower(out), tt.help)
		})
	}
}

// ---------------------------------------------------------------------------
// Persistent flags are present
// ---------------------------------------------------------------------------

func TestPersistentFlags(t *testing.T) {
	pf := rootCmd.PersistentFlags()

	expected := []string{"budget", "output", "fields", "dry-run", "yes", "quiet", "verbose", "no-color", "config"}
	for _, name := range expected {
		assert.NotNil(t, pf.Lookup(name), "root should have persistent flag %q", name)
	}
}

// ---------------------------------------------------------------------------
// --since-last flag presence
// ---------------------------------------------------------------------------

func TestSinceLastFlag_Present(t *testing.T) {
	tests := []struct {
		name string
		cmd  *cobra.Command
	}{
		{"transaction list", transactionListCmd},
		{"category list", categoryListCmd},
		{"scheduled list", scheduledListCmd},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := tt.cmd.Flags().Lookup("since-last")
			assert.NotNil(t, f, "%s should have --since-last flag", tt.name)
			if f != nil {
				assert.Equal(t, "false", f.DefValue)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// No-token error when token is not set
// ---------------------------------------------------------------------------

func TestNoTokenError(t *testing.T) {
	t.Setenv("YNAB_ACCESS_TOKEN", "")

	// Commands that call newClient should fail with a helpful message.
	cmds := [][]string{
		{"budget", "list"},
		{"account", "list"},
		{"category", "list"},
		{"payee", "list"},
		{"month", "list"},
		{"transaction", "list"},
		{"scheduled", "list"},
	}

	for _, args := range cmds {
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			_, err := executeCommand(args...)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "no access token")
		})
	}
}

// ---------------------------------------------------------------------------
// maskToken helper
// ---------------------------------------------------------------------------

func TestMaskToken(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"", "(not set)"},
		{"a", "*"},
		{"ab", "**"},
		{"abcd", "****"},
		{"abcde", "a***e"},
		{"abcdefgh", "a******h"},
		{"123456789", "1234*6789"},
		{"123456789012", "1234****9012"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			assert.Equal(t, tt.expected, maskToken(tt.input))
		})
	}
}
