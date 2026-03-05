package cmd

import (
	"context"
	"fmt"

	"github.com/gtg922r/nab/internal/api"
	"github.com/gtg922r/nab/internal/validate"
	"github.com/spf13/cobra"
)

var payeeCmd = &cobra.Command{
	Use:     "payee",
	Short:   "Manage payees",
	Long:    `List, view, and update YNAB payees within a budget.`,
	Aliases: []string{"payees", "p"},
}

var payeeListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List all payees",
	Long:    `List all payees in the selected budget.`,
	Aliases: []string{"ls"},
	Example: `  nab payee list
  nab payee list -o table
  nab payee list --fields id,name`,
	RunE: runPayeeList,
}

var payeeGetCmd = &cobra.Command{
	Use:     "get <id>",
	Short:   "Get a single payee",
	Long:    `Get detailed information for a single payee by its ID.`,
	Aliases: []string{"show", "view"},
	Example: `  nab payee get 12345678-1234-1234-1234-123456789abc`,
	Args:    cobra.ExactArgs(1),
	RunE:    runPayeeGet,
}

var payeeUpdateCmd = &cobra.Command{
	Use:     "update <id>",
	Short:   "Update a payee's name",
	Long:    `Update a payee's name by ID. Provide the new name via --name flag or a JSON payload.`,
	Aliases: []string{"edit", "rename"},
	Example: `  nab payee update 12345678-... --name "New Payee Name"
  nab payee update 12345678-... --json '{"name": "New Payee Name"}'`,
	Args:    cobra.ExactArgs(1),
	RunE:    runPayeeUpdate,
}

func init() {
	payeeUpdateCmd.Flags().String("json", "", "JSON payload for the payee update")
	payeeUpdateCmd.Flags().String("name", "", "new payee name")

	payeeCmd.AddCommand(payeeListCmd)
	payeeCmd.AddCommand(payeeGetCmd)
	payeeCmd.AddCommand(payeeUpdateCmd)
	rootCmd.AddCommand(payeeCmd)
}

func runPayeeList(cmd *cobra.Command, args []string) error {
	client, budgetID, err := newClient(cmd)
	if err != nil {
		return err
	}

	payees, _, err := client.GetPayees(context.Background(), budgetID, nil)
	if err != nil {
		return fmt.Errorf("fetching payees: %w", err)
	}

	return outputResult(cmd, payees)
}

func runPayeeGet(cmd *cobra.Command, args []string) error {
	payeeID := args[0]
	if err := validate.UUID(payeeID); err != nil {
		return fmt.Errorf("invalid payee ID: %w", err)
	}

	client, budgetID, err := newClient(cmd)
	if err != nil {
		return err
	}

	payee, err := client.GetPayee(context.Background(), budgetID, payeeID)
	if err != nil {
		return fmt.Errorf("fetching payee: %w", err)
	}

	return outputResult(cmd, payee)
}

func runPayeeUpdate(cmd *cobra.Command, args []string) error {
	payeeID := args[0]
	if err := validate.UUID(payeeID); err != nil {
		return fmt.Errorf("invalid payee ID: %w", err)
	}

	var payee api.SavePayee

	jsonPayload, _ := cmd.Flags().GetString("json")
	if jsonPayload != "" {
		if err := parseJSONPayload(jsonPayload, &payee); err != nil {
			return err
		}
	} else {
		name, _ := cmd.Flags().GetString("name")
		if name == "" {
			return fmt.Errorf("--name is required (or use --json)")
		}
		if err := validate.PayeeName(name); err != nil {
			return fmt.Errorf("invalid payee name: %w", err)
		}
		payee = api.SavePayee{Name: name}
	}

	if payee.Name == "" {
		return fmt.Errorf("payee name is required")
	}
	if err := validate.PayeeName(payee.Name); err != nil {
		return fmt.Errorf("invalid payee name: %w", err)
	}

	if isDryRun(cmd) {
		return outputDryRun(cmd, "PATCH", fmt.Sprintf("update payee %s", payeeID), payee)
	}

	if !confirmAction(cmd, fmt.Sprintf("Rename payee %s to %q?", payeeID, payee.Name)) {
		return fmt.Errorf("aborted")
	}

	client, budgetID, err := newClient(cmd)
	if err != nil {
		return err
	}

	updated, err := client.UpdatePayee(context.Background(), budgetID, payeeID, payee)
	if err != nil {
		return fmt.Errorf("updating payee: %w", err)
	}

	return outputResult(cmd, updated)
}
