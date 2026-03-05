package cmd

import (
	"context"
	"fmt"

	"github.com/pyronic/nab/internal/api"
	"github.com/pyronic/nab/internal/config"
	"github.com/pyronic/nab/internal/validate"
	"github.com/spf13/cobra"
)

// validFrequencies lists allowed values for the --frequency flag.
var validFrequencies = map[string]bool{
	"never":          true,
	"daily":          true,
	"weekly":         true,
	"everyOtherWeek": true,
	"twiceAMonth":    true,
	"every4Weeks":    true,
	"monthly":        true,
	"everyOtherMonth": true,
	"every3Months":   true,
	"every4Months":   true,
	"twiceAYear":     true,
	"yearly":         true,
	"everyOtherYear": true,
}

var scheduledCmd = &cobra.Command{
	Use:     "scheduled",
	Short:   "Manage scheduled transactions",
	Long:    `List, view, create, update, and delete scheduled (recurring) transactions.`,
	Aliases: []string{"sched", "st"},
}

// --- list ---

var scheduledListCmd = &cobra.Command{
	Use:   "list",
	Short: "List scheduled transactions",
	Long:  `List all scheduled transactions for the active budget.`,
	Example: `  nab scheduled list
  nab scheduled list -o table`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, budgetID, err := newClient(cmd)
		if err != nil {
			return err
		}

		sinceLast, _ := cmd.Flags().GetBool("since-last")

		var serverKnowledge *int64
		if sinceLast {
			sk, err := config.GetServerKnowledge(budgetID, "scheduled_transactions")
			if err != nil {
				return fmt.Errorf("loading delta state: %w", err)
			}
			if sk > 0 {
				serverKnowledge = &sk
			}
		}

		txns, sk, err := client.GetScheduledTransactions(context.Background(), budgetID, serverKnowledge)
		if err != nil {
			return err
		}

		// Persist delta state if --since-last was used.
		if sinceLast {
			if saveErr := config.SaveServerKnowledge(budgetID, "scheduled_transactions", sk); saveErr != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to save delta state: %v\n", saveErr)
			}
		}

		meta := map[string]interface{}{"server_knowledge": sk}
		return outputResultWithMeta(cmd, txns, meta)
	},
}

// --- get ---

var scheduledGetCmd = &cobra.Command{
	Use:   "get <scheduled-transaction-id>",
	Short: "Get a single scheduled transaction",
	Long:  `Retrieve a single scheduled transaction by ID, including subtransactions.`,
	Example: `  nab scheduled get 12345678-1234-1234-1234-123456789abc`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := validate.ResourceID(args[0]); err != nil {
			return fmt.Errorf("invalid scheduled transaction ID: %w", err)
		}

		client, budgetID, err := newClient(cmd)
		if err != nil {
			return err
		}

		txn, err := client.GetScheduledTransaction(context.Background(), budgetID, args[0])
		if err != nil {
			return err
		}
		return outputResult(cmd, txn)
	},
}

// --- create ---

var scheduledCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a scheduled transaction",
	Long: `Create a new scheduled transaction. Provide input as --json or use
convenience flags (--account, --date, --amount, --frequency, etc.).`,
	Example: `  # Using JSON:
  nab scheduled create --json '{"account_id":"...","date_first":"2024-02-01","frequency":"monthly","amount":-50000}'

  # Using convenience flags:
  nab scheduled create --account <id> --date 2024-02-01 --frequency monthly --amount "-50.00" --payee "Rent"

  # Dry run:
  nab scheduled create --account <id> --date 2024-02-01 --frequency monthly --amount -50000 --dry-run`,
	RunE: func(cmd *cobra.Command, args []string) error {
		jsonStr, _ := cmd.Flags().GetString("json")

		var txn api.SaveScheduledTransaction

		if jsonStr != "" {
			if err := parseJSONPayload(jsonStr, &txn); err != nil {
				return err
			}
		} else {
			var err error
			txn, err = buildSaveScheduledFromFlags(cmd)
			if err != nil {
				return err
			}
		}

		// Validate required fields.
		if txn.AccountID == "" {
			return fmt.Errorf("account_id is required (use --account or include in --json)")
		}
		if err := validate.ResourceID(txn.AccountID); err != nil {
			return fmt.Errorf("invalid account_id: %w", err)
		}
		if txn.DateFirst == "" {
			return fmt.Errorf("date_first is required (use --date or include in --json)")
		}
		if err := validate.Date(txn.DateFirst); err != nil {
			return fmt.Errorf("invalid date_first: %w", err)
		}
		if txn.Frequency == "" {
			return fmt.Errorf("frequency is required (use --frequency or include in --json)")
		}
		if !validFrequencies[txn.Frequency] {
			return fmt.Errorf("invalid frequency %q: see --help for valid values", txn.Frequency)
		}
		if err := validateOptionalScheduledFields(txn.PayeeName, txn.Memo, txn.CategoryID, txn.PayeeID); err != nil {
			return err
		}

		if isDryRun(cmd) {
			return outputDryRun(cmd, "POST", "scheduled create", txn)
		}

		client, budgetID, err := newClient(cmd)
		if err != nil {
			return err
		}

		result, err := client.CreateScheduledTransaction(context.Background(), budgetID, txn)
		if err != nil {
			return err
		}
		return outputResult(cmd, result)
	},
}

// --- update ---

var scheduledUpdateCmd = &cobra.Command{
	Use:   "update <scheduled-transaction-id>",
	Short: "Update a scheduled transaction",
	Long:  `Update an existing scheduled transaction by ID. Provide changes as --json or use convenience flags.`,
	Example: `  nab scheduled update <id> --json '{"amount":-75000}'
  nab scheduled update <id> --amount "-75.00" --frequency weekly
  nab scheduled update <id> --memo "Updated" --dry-run`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := validate.ResourceID(args[0]); err != nil {
			return fmt.Errorf("invalid scheduled transaction ID: %w", err)
		}

		jsonStr, _ := cmd.Flags().GetString("json")

		var txn api.SaveScheduledTransaction

		if jsonStr != "" {
			if err := parseJSONPayload(jsonStr, &txn); err != nil {
				return err
			}
		} else {
			var err error
			txn, err = buildSaveScheduledFromFlags(cmd)
			if err != nil {
				return err
			}
		}

		// Validate whatever fields are set.
		if txn.AccountID != "" {
			if err := validate.ResourceID(txn.AccountID); err != nil {
				return fmt.Errorf("invalid account_id: %w", err)
			}
		}
		if txn.DateFirst != "" {
			if err := validate.Date(txn.DateFirst); err != nil {
				return fmt.Errorf("invalid date_first: %w", err)
			}
		}
		if txn.Frequency != "" && !validFrequencies[txn.Frequency] {
			return fmt.Errorf("invalid frequency %q: see --help for valid values", txn.Frequency)
		}
		if err := validateOptionalScheduledFields(txn.PayeeName, txn.Memo, txn.CategoryID, txn.PayeeID); err != nil {
			return err
		}

		if isDryRun(cmd) {
			return outputDryRun(cmd, "PUT", "scheduled update", txn)
		}

		client, budgetID, err := newClient(cmd)
		if err != nil {
			return err
		}

		result, err := client.UpdateScheduledTransaction(context.Background(), budgetID, args[0], txn)
		if err != nil {
			return err
		}
		return outputResult(cmd, result)
	},
}

// --- delete ---

var scheduledDeleteCmd = &cobra.Command{
	Use:   "delete <scheduled-transaction-id>",
	Short: "Delete a scheduled transaction",
	Long:  `Delete a scheduled transaction by ID. Requires confirmation unless --yes is provided.`,
	Example: `  nab scheduled delete <id>
  nab scheduled delete <id> --yes`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := validate.ResourceID(args[0]); err != nil {
			return fmt.Errorf("invalid scheduled transaction ID: %w", err)
		}

		if isDryRun(cmd) {
			return outputDryRun(cmd, "DELETE", "scheduled delete", map[string]string{"id": args[0]})
		}

		if !confirmAction(cmd, fmt.Sprintf("Delete scheduled transaction %s?", args[0])) {
			return fmt.Errorf("aborted")
		}

		client, budgetID, err := newClient(cmd)
		if err != nil {
			return err
		}

		if err := client.DeleteScheduledTransaction(context.Background(), budgetID, args[0]); err != nil {
			return err
		}

		if !isQuiet(cmd) {
			fmt.Fprintf(cmd.OutOrStdout(), "Scheduled transaction %s deleted.\n", args[0])
		}
		return nil
	},
}

// --- helpers ---

// validateOptionalScheduledFields validates optional scheduled transaction fields.
func validateOptionalScheduledFields(payeeName, memo, categoryID, payeeID *string) error {
	if payeeName != nil {
		if err := validate.PayeeName(*payeeName); err != nil {
			return err
		}
	}
	if memo != nil {
		if err := validate.Memo(*memo); err != nil {
			return err
		}
	}
	if categoryID != nil {
		if err := validate.ResourceID(*categoryID); err != nil {
			return fmt.Errorf("invalid category_id: %w", err)
		}
	}
	if payeeID != nil {
		if err := validate.ResourceID(*payeeID); err != nil {
			return fmt.Errorf("invalid payee_id: %w", err)
		}
	}
	return nil
}

// buildSaveScheduledFromFlags constructs a SaveScheduledTransaction from flags.
func buildSaveScheduledFromFlags(cmd *cobra.Command) (api.SaveScheduledTransaction, error) {
	var txn api.SaveScheduledTransaction

	if cmd.Flags().Changed("account") {
		v, _ := cmd.Flags().GetString("account")
		txn.AccountID = v
	}
	if cmd.Flags().Changed("date") {
		v, _ := cmd.Flags().GetString("date")
		txn.DateFirst = v
	}
	if cmd.Flags().Changed("frequency") {
		v, _ := cmd.Flags().GetString("frequency")
		txn.Frequency = v
	}
	if cmd.Flags().Changed("amount") {
		v, _ := cmd.Flags().GetString("amount")
		millis, err := parseAmountInput(v)
		if err != nil {
			return txn, fmt.Errorf("invalid --amount: %w", err)
		}
		txn.Amount = millis
	}
	if cmd.Flags().Changed("payee") {
		v, _ := cmd.Flags().GetString("payee")
		txn.PayeeName = &v
	}
	if cmd.Flags().Changed("payee-id") {
		v, _ := cmd.Flags().GetString("payee-id")
		txn.PayeeID = &v
	}
	if cmd.Flags().Changed("category") {
		v, _ := cmd.Flags().GetString("category")
		txn.CategoryID = &v
	}
	if cmd.Flags().Changed("memo") {
		v, _ := cmd.Flags().GetString("memo")
		txn.Memo = &v
	}
	if cmd.Flags().Changed("flag") {
		v, _ := cmd.Flags().GetString("flag")
		validFlags := map[string]bool{"red": true, "orange": true, "yellow": true, "green": true, "blue": true, "purple": true}
		if !validFlags[v] {
			return txn, fmt.Errorf("invalid --flag %q: must be red, orange, yellow, green, blue, or purple", v)
		}
		txn.FlagColor = &v
	}

	return txn, nil
}

func init() {
	rootCmd.AddCommand(scheduledCmd)

	scheduledListCmd.Flags().Bool("since-last", false, "use stored server_knowledge for delta requests (only returns changes since last call)")

	scheduledCmd.AddCommand(scheduledListCmd)
	scheduledCmd.AddCommand(scheduledGetCmd)
	scheduledCmd.AddCommand(scheduledCreateCmd)
	scheduledCmd.AddCommand(scheduledUpdateCmd)
	scheduledCmd.AddCommand(scheduledDeleteCmd)

	// create/update shared flags
	for _, c := range []*cobra.Command{scheduledCreateCmd, scheduledUpdateCmd} {
		f := c.Flags()
		f.String("json", "", "full scheduled transaction JSON payload")
		f.String("account", "", "account ID")
		f.String("date", "", "first occurrence date (YYYY-MM-DD)")
		f.String("frequency", "", "recurrence: never, daily, weekly, everyOtherWeek, twiceAMonth, monthly, everyOtherMonth, twiceAYear, yearly, everyOtherYear")
		f.String("amount", "", `amount: human (e.g. "-50.00") or milliunits (e.g. "-50000")`)
		f.String("payee", "", "payee name")
		f.String("payee-id", "", "payee ID")
		f.String("category", "", "category ID")
		f.String("memo", "", "memo")
		f.String("flag", "", "flag color: red, orange, yellow, green, blue, purple")
	}
}
