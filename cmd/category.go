package cmd

import (
	"context"
	"fmt"

	"github.com/pyronic/nab/internal/api"
	"github.com/pyronic/nab/internal/config"
	"github.com/pyronic/nab/internal/output"
	"github.com/pyronic/nab/internal/validate"
	"github.com/spf13/cobra"
)

var categoryCmd = &cobra.Command{
	Use:     "category",
	Short:   "Manage categories",
	Long:    `List, view, create, update, and budget YNAB categories.`,
	Aliases: []string{"categories", "cat", "c"},
}

var categoryListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List categories grouped by category group",
	Long:    `List all category groups with their child categories for the selected budget.`,
	Aliases: []string{"ls"},
	Example: `  nab category list
  nab category list -o table
  nab category list --fields id,name,budgeted,balance`,
	RunE: runCategoryList,
}

var categoryGetCmd = &cobra.Command{
	Use:     "get <id>",
	Short:   "Get a single category",
	Long:    `Get detailed information for a single category by its ID.`,
	Aliases: []string{"show", "view"},
	Example: `  nab category get 12345678-1234-1234-1234-123456789abc`,
	Args:    cobra.ExactArgs(1),
	RunE:    runCategoryGet,
}

var categoryCreateCmd = &cobra.Command{
	Use:     "create",
	Short:   "Create a new category",
	Long:    `Create a new category in the selected budget. Provide details via flags or a JSON payload.`,
	Aliases: []string{"new", "add"},
	Example: `  # Create with flags
  nab category create --name "Groceries" --group 12345678-1234-1234-1234-123456789abc

  # Create with JSON payload
  nab category create --json '{"name": "Dining Out", "category_group_id": "..."}'`,
	RunE: runCategoryCreate,
}

var categoryUpdateCmd = &cobra.Command{
	Use:     "update <id>",
	Short:   "Update a category",
	Long:    `Update an existing category by ID. Provide changes via a JSON payload.`,
	Aliases: []string{"edit"},
	Example: `  nab category update 12345678-... --json '{"name": "New Name"}'`,
	Args:    cobra.ExactArgs(1),
	RunE:    runCategoryUpdate,
}

var categoryBudgetCmd = &cobra.Command{
	Use:   "budget <id> <month> <amount>",
	Short: "Set budgeted amount for a category in a month",
	Long: `Set the budgeted amount for a category in a specific month.

The month should be in YYYY-MM-DD format (first of the month, e.g. 2024-01-01).
The amount is always in currency units (e.g. 500 means $500.00, 150.50 means $150.50).
For raw milliunits, use the --json flag on other commands.`,
	Aliases: []string{"assign", "set"},
	Example: `  nab category budget 12345678-... 2024-06-01 500
  nab category budget 12345678-... 2024-06-01 150.50`,
	Args: cobra.ExactArgs(3),
	RunE: runCategoryBudget,
}

func init() {
	categoryListCmd.Flags().Bool("since-last", false, "use stored server_knowledge for delta requests (only returns changes since last call)")

	categoryCreateCmd.Flags().String("json", "", "JSON payload for the category")
	categoryCreateCmd.Flags().String("name", "", "category name")
	categoryCreateCmd.Flags().String("group", "", "category group ID")

	categoryUpdateCmd.Flags().String("json", "", "JSON payload for the category update")

	categoryCmd.AddCommand(categoryListCmd)
	categoryCmd.AddCommand(categoryGetCmd)
	categoryCmd.AddCommand(categoryCreateCmd)
	categoryCmd.AddCommand(categoryUpdateCmd)
	categoryCmd.AddCommand(categoryBudgetCmd)
	rootCmd.AddCommand(categoryCmd)
}

func runCategoryList(cmd *cobra.Command, args []string) error {
	client, budgetID, err := newClient(cmd)
	if err != nil {
		return err
	}

	sinceLast, _ := cmd.Flags().GetBool("since-last")

	var serverKnowledge *int64
	if sinceLast {
		sk, err := config.GetServerKnowledge(budgetID, "categories")
		if err != nil {
			return fmt.Errorf("loading delta state: %w", err)
		}
		if sk > 0 {
			serverKnowledge = &sk
		}
	}

	groups, sk, err := client.GetCategories(context.Background(), budgetID, serverKnowledge)
	if err != nil {
		return fmt.Errorf("fetching categories: %w", err)
	}

	// Persist delta state if --since-last was used.
	if sinceLast {
		if saveErr := config.SaveServerKnowledge(budgetID, "categories", sk); saveErr != nil {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to save delta state: %v\n", saveErr)
		}
	}

	meta := map[string]interface{}{"server_knowledge": sk}
	return outputResultWithMeta(cmd, groups, meta)
}

func runCategoryGet(cmd *cobra.Command, args []string) error {
	categoryID := args[0]
	if err := validate.UUID(categoryID); err != nil {
		return fmt.Errorf("invalid category ID: %w", err)
	}

	client, budgetID, err := newClient(cmd)
	if err != nil {
		return err
	}

	category, err := client.GetCategory(context.Background(), budgetID, categoryID)
	if err != nil {
		return fmt.Errorf("fetching category: %w", err)
	}

	return outputResult(cmd, category)
}

func runCategoryCreate(cmd *cobra.Command, args []string) error {
	var cat api.SaveCategory

	jsonPayload, _ := cmd.Flags().GetString("json")
	if jsonPayload != "" {
		if err := parseJSONPayload(jsonPayload, &cat); err != nil {
			return err
		}
	} else {
		name, _ := cmd.Flags().GetString("name")
		groupID, _ := cmd.Flags().GetString("group")

		if name == "" {
			return fmt.Errorf("--name is required (or use --json)")
		}
		if groupID == "" {
			return fmt.Errorf("--group is required (or use --json)")
		}
		if err := validate.UUID(groupID); err != nil {
			return fmt.Errorf("invalid group ID: %w", err)
		}

		cat = api.SaveCategory{
			Name:            &name,
			CategoryGroupID: &groupID,
		}
	}

	if cat.CategoryGroupID != nil {
		if err := validate.UUID(*cat.CategoryGroupID); err != nil {
			return fmt.Errorf("invalid category_group_id: %w", err)
		}
	}

	if isDryRun(cmd) {
		return outputDryRun(cmd, "POST", "create category", cat)
	}

	if !confirmAction(cmd, "Create category?") {
		return fmt.Errorf("aborted")
	}

	client, budgetID, err := newClient(cmd)
	if err != nil {
		return err
	}

	category, err := client.CreateCategory(context.Background(), budgetID, cat)
	if err != nil {
		return fmt.Errorf("creating category: %w", err)
	}

	return outputResult(cmd, category)
}

func runCategoryUpdate(cmd *cobra.Command, args []string) error {
	categoryID := args[0]
	if err := validate.UUID(categoryID); err != nil {
		return fmt.Errorf("invalid category ID: %w", err)
	}

	jsonPayload, _ := cmd.Flags().GetString("json")
	if jsonPayload == "" {
		return fmt.Errorf("--json is required for category update")
	}

	var cat api.SaveCategory
	if err := parseJSONPayload(jsonPayload, &cat); err != nil {
		return err
	}

	if isDryRun(cmd) {
		return outputDryRun(cmd, "PATCH", fmt.Sprintf("update category %s", categoryID), cat)
	}

	if !confirmAction(cmd, fmt.Sprintf("Update category %s?", categoryID)) {
		return fmt.Errorf("aborted")
	}

	client, budgetID, err := newClient(cmd)
	if err != nil {
		return err
	}

	category, err := client.UpdateCategory(context.Background(), budgetID, categoryID, cat)
	if err != nil {
		return fmt.Errorf("updating category: %w", err)
	}

	return outputResult(cmd, category)
}

func runCategoryBudget(cmd *cobra.Command, args []string) error {
	categoryID := args[0]
	month := args[1]
	amountStr := args[2]

	if err := validate.UUID(categoryID); err != nil {
		return fmt.Errorf("invalid category ID: %w", err)
	}
	if err := validate.Date(month); err != nil {
		return fmt.Errorf("invalid month: %w", err)
	}

	amount, err := output.ParseAmount(amountStr)
	if err != nil {
		return fmt.Errorf("invalid amount: %w", err)
	}

	payload := api.SaveMonthCategory{
		Budgeted: amount,
	}

	if isDryRun(cmd) {
		return outputDryRun(cmd, "PATCH", fmt.Sprintf("set budget for category %s in %s", categoryID, month), payload)
	}

	if !confirmAction(cmd, fmt.Sprintf("Set budgeted amount to %s for %s?", output.FormatAmount(amount, "$"), month)) {
		return fmt.Errorf("aborted")
	}

	client, budgetID, err := newClient(cmd)
	if err != nil {
		return err
	}

	category, err := client.UpdateMonthCategory(context.Background(), budgetID, categoryID, month, payload)
	if err != nil {
		return fmt.Errorf("updating month category: %w", err)
	}

	return outputResult(cmd, category)
}
