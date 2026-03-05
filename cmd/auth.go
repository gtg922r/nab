package cmd

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/pyronic/nab/internal/api"
	"github.com/pyronic/nab/internal/config"
	"github.com/spf13/cobra"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage authentication",
	Long:  `Manage your YNAB API access token. Set up a new token or check your current authentication status.`,
}

var authSetupCmd = &cobra.Command{
	Use:   "setup",
	Short: "Set up your YNAB access token",
	Long: `Interactively configure your YNAB personal access token.

You can generate a token at https://app.ynab.com/settings/developer.
The token is saved to your config file at ~/.config/nab/config.toml.`,
	Aliases: []string{"init", "login"},
	Example: `  # Interactive setup
  nab auth setup

  # Or set via environment variable instead
  export YNAB_ACCESS_TOKEN=your-token-here`,
	RunE: runAuthSetup,
}

var authStatusCmd = &cobra.Command{
	Use:     "status",
	Short:   "Show current authentication status",
	Long:    `Check whether a valid access token is configured and display the authenticated user.`,
	Aliases: []string{"whoami"},
	Example: `  nab auth status`,
	RunE:    runAuthStatus,
}

func init() {
	authCmd.AddCommand(authSetupCmd)
	authCmd.AddCommand(authStatusCmd)
	rootCmd.AddCommand(authCmd)
}

func runAuthSetup(cmd *cobra.Command, args []string) error {
	out := cmd.ErrOrStderr()
	fmt.Fprintln(out, "YNAB Access Token Setup")
	fmt.Fprintln(out, "Generate a token at: https://app.ynab.com/settings/developer")
	fmt.Fprintln(out)
	fmt.Fprint(out, "Enter your access token: ")

	reader := bufio.NewReader(os.Stdin)
	token, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("reading input: %w", err)
	}
	token = strings.TrimSpace(token)

	if token == "" {
		return fmt.Errorf("token cannot be empty")
	}

	// Validate the token by calling the API.
	fmt.Fprintln(out, "Validating token...")
	client := api.NewClient(token)
	budgets, err := client.GetBudgets(context.Background())
	if err != nil {
		return fmt.Errorf("token validation failed: %w", err)
	}

	fmt.Fprintf(out, "\u2713 Token is valid. Found %d budget(s).\n", len(budgets))

	// Load existing config or create new one.
	cfg, err := config.Load()
	if err != nil {
		cfg = &config.Config{}
	}
	cfg.AccessToken = token

	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	fmt.Fprintln(out, "\u2713 Token saved to config file.")
	return nil
}

func runAuthStatus(cmd *cobra.Command, args []string) error {
	token := config.GetToken()

	if token == "" {
		result := map[string]interface{}{
			"authenticated": false,
			"message":       "No access token configured. Run 'nab auth setup' or set YNAB_ACCESS_TOKEN.",
		}
		return outputResult(cmd, result)
	}

	// Mask the token for display.
	masked := token
	if len(masked) > 8 {
		masked = masked[:4] + strings.Repeat("*", len(masked)-8) + masked[len(masked)-4:]
	}

	// Try to validate by fetching budgets.
	client := api.NewClient(token)
	budgets, err := client.GetBudgets(context.Background())
	if err != nil {
		result := map[string]interface{}{
			"authenticated": false,
			"token":         masked,
			"error":         err.Error(),
		}
		return outputResult(cmd, result)
	}

	budgetNames := make([]string, len(budgets))
	for i, b := range budgets {
		budgetNames[i] = b.Name
	}

	result := map[string]interface{}{
		"authenticated": true,
		"token":         masked,
		"budgets":       len(budgets),
		"budget_names":  budgetNames,
	}
	return outputResult(cmd, result)
}
