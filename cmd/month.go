package cmd

import (
	"context"
	"fmt"

	"github.com/pyronic/nab/internal/validate"
	"github.com/spf13/cobra"
)

var monthCmd = &cobra.Command{
	Use:     "month",
	Short:   "Manage budget months",
	Long:    `List and view YNAB budget months with income, budgeted, and activity summaries.`,
	Aliases: []string{"months", "m"},
}

var monthListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List budget months",
	Long:    `List all budget months for the selected budget.`,
	Aliases: []string{"ls"},
	Example: `  nab month list
  nab month list -o table
  nab month list --fields month,income,budgeted,activity`,
	RunE: runMonthList,
}

var monthGetCmd = &cobra.Command{
	Use:   "get <month>",
	Short: "Get month detail with categories",
	Long: `Get detailed information for a single budget month, including
category-level budgeted amounts, activity, and balances.

The month argument accepts YYYY-MM-DD format (first of month) or "current"
for the current month.`,
	Aliases: []string{"show", "view"},
	Example: `  nab month get current
  nab month get 2024-06-01
  nab month get 2024-01-01 -o table`,
	Args: cobra.ExactArgs(1),
	RunE: runMonthGet,
}

func init() {
	monthCmd.AddCommand(monthListCmd)
	monthCmd.AddCommand(monthGetCmd)
	rootCmd.AddCommand(monthCmd)
}

func runMonthList(cmd *cobra.Command, args []string) error {
	client, budgetID, err := newClient(cmd)
	if err != nil {
		return err
	}

	months, _, err := client.GetMonths(context.Background(), budgetID, nil)
	if err != nil {
		return fmt.Errorf("fetching months: %w", err)
	}

	return outputResult(cmd, months)
}

func runMonthGet(cmd *cobra.Command, args []string) error {
	month := args[0]

	// Allow "current" as a special keyword.
	if month != "current" {
		if err := validate.Date(month); err != nil {
			return fmt.Errorf("invalid month: %w (use YYYY-MM-DD or 'current')", err)
		}
	}

	client, budgetID, err := newClient(cmd)
	if err != nil {
		return err
	}

	detail, err := client.GetMonth(context.Background(), budgetID, month)
	if err != nil {
		return fmt.Errorf("fetching month: %w", err)
	}

	return outputResult(cmd, detail)
}
