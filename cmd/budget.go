package cmd

import (
	"context"
	"fmt"

	"github.com/gtg922r/nab/internal/validate"
	"github.com/spf13/cobra"
)

var budgetCmd = &cobra.Command{
	Use:     "budget",
	Short:   "Manage budgets",
	Long:    `List, view, and inspect YNAB budgets.`,
	Aliases: []string{"budgets", "b"},
}

var budgetListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List all budgets",
	Long:    `List all budgets accessible with the current access token.`,
	Aliases: []string{"ls"},
	Example: `  nab budget list
  nab budget list -o table`,
	RunE: runBudgetList,
}

var budgetGetCmd = &cobra.Command{
	Use:   "get [id]",
	Short: "Get budget detail",
	Long: `Get detailed information for a budget including accounts, categories,
payees, and transactions. Defaults to "last-used" if no ID is provided.`,
	Aliases: []string{"show", "view"},
	Example: `  nab budget get
  nab budget get last-used
  nab budget get 12345678-1234-1234-1234-123456789abc`,
	Args: cobra.MaximumNArgs(1),
	RunE: runBudgetGet,
}

var budgetSettingsCmd = &cobra.Command{
	Use:   "settings [id]",
	Short: "Get budget settings",
	Long:  `Get date and currency format settings for a budget. Defaults to "last-used" if no ID is provided.`,
	Example: `  nab budget settings
  nab budget settings 12345678-1234-1234-1234-123456789abc`,
	Args: cobra.MaximumNArgs(1),
	RunE: runBudgetSettings,
}

func init() {
	budgetCmd.AddCommand(budgetListCmd)
	budgetCmd.AddCommand(budgetGetCmd)
	budgetCmd.AddCommand(budgetSettingsCmd)
	rootCmd.AddCommand(budgetCmd)
}

func resolveBudgetID(args []string) (string, error) {
	if len(args) > 0 && args[0] != "" {
		id := args[0]
		if id != "last-used" {
			if err := validate.UUID(id); err != nil {
				return "", fmt.Errorf("invalid budget ID: %w", err)
			}
		}
		return id, nil
	}
	return getBudgetID(), nil
}

func runBudgetList(cmd *cobra.Command, args []string) error {
	client, _, err := newClient(cmd)
	if err != nil {
		return err
	}

	budgets, err := client.GetBudgets(context.Background())
	if err != nil {
		return fmt.Errorf("fetching budgets: %w", err)
	}

	return outputResult(cmd, budgets)
}

func runBudgetGet(cmd *cobra.Command, args []string) error {
	budgetID, err := resolveBudgetID(args)
	if err != nil {
		return err
	}

	client, _, err := newClient(cmd)
	if err != nil {
		return err
	}

	budget, sk, err := client.GetBudget(context.Background(), budgetID)
	if err != nil {
		return fmt.Errorf("fetching budget: %w", err)
	}

	meta := map[string]interface{}{
		"server_knowledge": sk,
	}
	return outputResultWithMeta(cmd, budget, meta)
}

func runBudgetSettings(cmd *cobra.Command, args []string) error {
	budgetID, err := resolveBudgetID(args)
	if err != nil {
		return err
	}

	client, _, err := newClient(cmd)
	if err != nil {
		return err
	}

	settings, err := client.GetBudgetSettings(context.Background(), budgetID)
	if err != nil {
		return fmt.Errorf("fetching budget settings: %w", err)
	}

	return outputResult(cmd, settings)
}
