package cmd

import (
	"fmt"
	"strings"

	"github.com/pyronic/nab/internal/config"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage nab configuration",
	Long:  `Show or modify the nab configuration (access token, default budget, output format).`,
}

// --- show ---

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	Long:  `Display the current nab configuration. The access token is masked for security.`,
	Example: `  nab config show
  nab config show -o table`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("load config: %w", err)
		}

		// Mask the token for display.
		maskedToken := maskToken(cfg.AccessToken)

		format := viper.GetString("output")

		if format == "table" {
			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "%-20s %s\n", "KEY", "VALUE")
			fmt.Fprintf(out, "%-20s %s\n", "---", "-----")
			fmt.Fprintf(out, "%-20s %s\n", "access_token", maskedToken)
			fmt.Fprintf(out, "%-20s %s\n", "default_budget", cfg.DefaultBudget)
			fmt.Fprintf(out, "%-20s %s\n", "default_output", cfg.DefaultOutput)

			// Show resolved source info.
			cfgFile := viper.ConfigFileUsed()
			if cfgFile != "" {
				fmt.Fprintf(out, "\nConfig file: %s\n", cfgFile)
			} else {
				fmt.Fprintln(out, "\nNo config file found.")
			}
			return nil
		}

		// JSON output.
		result := map[string]interface{}{
			"access_token":   maskedToken,
			"default_budget": cfg.DefaultBudget,
			"default_output": cfg.DefaultOutput,
		}
		return outputResult(cmd, result)
	},
}

// --- set ---

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a configuration value",
	Long: `Set a persistent configuration value. Valid keys:
  - access_token    YNAB personal access token
  - default_budget  default budget ID (or 'last-used')
  - default_output  default output format (json, table, csv)`,
	Example: `  nab config set access_token "your-token-here"
  nab config set default_budget last-used
  nab config set default_output table`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		key := args[0]
		value := args[1]

		// Validate the key.
		validKeys := map[string]bool{
			"access_token":   true,
			"default_budget": true,
			"default_output": true,
		}
		if !validKeys[key] {
			return fmt.Errorf("unknown config key %q; valid keys: access_token, default_budget, default_output", key)
		}

		// Validate values.
		if key == "default_output" {
			switch value {
			case "json", "table", "csv":
				// valid
			default:
				return fmt.Errorf("invalid output format %q: must be json, table, or csv", value)
			}
		}

		if isDryRun(cmd) {
			return outputDryRun(cmd, "WRITE", "config set", map[string]string{"key": key, "value": value})
		}

		// Load existing config, update, and save.
		cfg, err := config.Load()
		if err != nil {
			return fmt.Errorf("load config: %w", err)
		}

		switch key {
		case "access_token":
			cfg.AccessToken = value
		case "default_budget":
			cfg.DefaultBudget = value
		case "default_output":
			cfg.DefaultOutput = value
		}

		if err := config.Save(cfg); err != nil {
			return fmt.Errorf("save config: %w", err)
		}

		if !isQuiet(cmd) {
			displayValue := value
			if key == "access_token" {
				displayValue = maskToken(value)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Set %s = %s\n", key, displayValue)
		}
		return nil
	},
}

// maskToken masks all but the last 4 characters of a token.
func maskToken(token string) string {
	if token == "" {
		return "(not set)"
	}
	if len(token) <= 4 {
		return strings.Repeat("*", len(token))
	}
	return strings.Repeat("*", len(token)-4) + token[len(token)-4:]
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configShowCmd)
	configCmd.AddCommand(configSetCmd)
}
