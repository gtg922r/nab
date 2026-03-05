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

var transactionCmd = &cobra.Command{
	Use:   "transaction",
	Short: "Manage transactions",
	Long:  `List, view, create, update, delete, and import transactions.`,
	Aliases: []string{"txn", "tx"},
}

// --- list ---

var transactionListCmd = &cobra.Command{
	Use:   "list",
	Short: "List transactions",
	Long:  `List transactions for the active budget, optionally filtered by date, type, account, category, or payee.`,
	Example: `  nab transaction list
  nab transaction list --since 2024-01-01
  nab transaction list --type unapproved
  nab transaction list --account <account-id>
  nab transaction list --category <category-id> --since 2024-06-01
  nab transaction list --payee <payee-id>`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, budgetID, err := newClient(cmd)
		if err != nil {
			return err
		}
		ctx := context.Background()

		since, _ := cmd.Flags().GetString("since")
		txnType, _ := cmd.Flags().GetString("type")
		accountID, _ := cmd.Flags().GetString("account")
		categoryID, _ := cmd.Flags().GetString("category")
		payeeID, _ := cmd.Flags().GetString("payee")
		sinceLast, _ := cmd.Flags().GetBool("since-last")

		// --since and --since-last are mutually exclusive.
		if since != "" && sinceLast {
			return fmt.Errorf("--since and --since-last are mutually exclusive")
		}

		// Validate inputs.
		if since != "" {
			if err := validate.Date(since); err != nil {
				return err
			}
		}
		if txnType != "" && txnType != "uncategorized" && txnType != "unapproved" {
			return fmt.Errorf("invalid --type %q: must be 'uncategorized' or 'unapproved'", txnType)
		}
		if accountID != "" {
			if err := validate.ResourceID(accountID); err != nil {
				return fmt.Errorf("invalid --account: %w", err)
			}
		}
		if categoryID != "" {
			if err := validate.ResourceID(categoryID); err != nil {
				return fmt.Errorf("invalid --category: %w", err)
			}
		}
		if payeeID != "" {
			if err := validate.ResourceID(payeeID); err != nil {
				return fmt.Errorf("invalid --payee: %w", err)
			}
		}

		// --since-last only works with the main transactions endpoint (not by-account/category/payee).
		if sinceLast && (accountID != "" || categoryID != "" || payeeID != "") {
			return fmt.Errorf("--since-last cannot be combined with --account, --category, or --payee")
		}

		filter := api.TransactionFilter{}
		if since != "" {
			filter.SinceDate = &since
		}
		if txnType != "" {
			filter.Type = &txnType
		}

		// Load delta server_knowledge if --since-last is set.
		if sinceLast {
			sk, err := config.GetServerKnowledge(budgetID, "transactions")
			if err != nil {
				return fmt.Errorf("loading delta state: %w", err)
			}
			if sk > 0 {
				filter.ServerKnowledge = &sk
			}
		}

		// Use specialized endpoints when filtering by account/category/payee.
		switch {
		case accountID != "":
			txns, err := client.GetTransactionsByAccount(ctx, budgetID, accountID, filter)
			if err != nil {
				return err
			}
			return outputResult(cmd, txns)
		case categoryID != "":
			txns, err := client.GetTransactionsByCategory(ctx, budgetID, categoryID, filter)
			if err != nil {
				return err
			}
			return outputResult(cmd, txns)
		case payeeID != "":
			txns, err := client.GetTransactionsByPayee(ctx, budgetID, payeeID, filter)
			if err != nil {
				return err
			}
			return outputResult(cmd, txns)
		default:
			txns, sk, err := client.GetTransactions(ctx, budgetID, filter)
			if err != nil {
				return err
			}

			// Persist delta state if --since-last was used.
			if sinceLast {
				if saveErr := config.SaveServerKnowledge(budgetID, "transactions", sk); saveErr != nil {
					fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to save delta state: %v\n", saveErr)
				}
			}

			meta := map[string]interface{}{"server_knowledge": sk}
			return outputResultWithMeta(cmd, txns, meta)
		}
	},
}

// --- get ---

var transactionGetCmd = &cobra.Command{
	Use:   "get <transaction-id>",
	Short: "Get a single transaction",
	Long:  `Retrieve a single transaction by ID, including any subtransactions.`,
	Example: `  nab transaction get 12345678-1234-1234-1234-123456789abc`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := validate.ResourceID(args[0]); err != nil {
			return fmt.Errorf("invalid transaction ID: %w", err)
		}

		client, budgetID, err := newClient(cmd)
		if err != nil {
			return err
		}

		txn, err := client.GetTransaction(context.Background(), budgetID, args[0])
		if err != nil {
			return err
		}
		return outputResult(cmd, txn)
	},
}

// --- create ---

var transactionCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a transaction",
	Long: `Create a new transaction. Provide input as --json or use convenience flags.

Amounts are always in currency units: -50 means -$50.00, 25.12 means $25.12.
For raw milliunits, use the --json flag with the API's native format.`,
	Example: `  # Using JSON:
  nab transaction create --json '{"account_id":"...","date":"2024-01-15","amount":-50000,"payee_name":"Store"}'

  # Using convenience flags:
  # Amounts are always in currency units (e.g. 50 = $50.00):
  nab transaction create --account <id> --date 2024-01-15 --amount -50 --payee "Coffee Shop" --category <id>

  # Dry run (shows request without sending):
  nab transaction create --account <id> --date 2024-01-15 --amount -50 --payee "Store" --dry-run`,
	RunE: func(cmd *cobra.Command, args []string) error {
		jsonStr, _ := cmd.Flags().GetString("json")

		var txn api.SaveTransaction

		if jsonStr != "" {
			if err := parseJSONPayload(jsonStr, &txn); err != nil {
				return err
			}
		} else {
			var err error
			txn, err = buildSaveTransactionFromFlags(cmd)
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
		if txn.Date == "" {
			return fmt.Errorf("date is required (use --date or include in --json)")
		}
		if err := validate.Date(txn.Date); err != nil {
			return err
		}
		if err := validateOptionalTxnFields(txn.PayeeName, txn.Memo, txn.CategoryID, txn.PayeeID); err != nil {
			return err
		}

		if isDryRun(cmd) {
			return outputDryRun(cmd, "POST", "transaction create", txn)
		}

		client, budgetID, err := newClient(cmd)
		if err != nil {
			return err
		}

		result, err := client.CreateTransaction(context.Background(), budgetID, txn)
		if err != nil {
			return err
		}
		return outputResult(cmd, result)
	},
}

// --- update ---

var transactionUpdateCmd = &cobra.Command{
	Use:   "update <transaction-id>",
	Short: "Update a transaction",
	Long:  `Update an existing transaction by ID. Provide changes as --json or use convenience flags.`,
	Example: `  # Using JSON:
  nab transaction update <id> --json '{"amount":-75000,"memo":"Updated memo"}'

  # Using convenience flags:
  nab transaction update <id> --amount -75 --memo "Updated memo"

  # Dry run:
  nab transaction update <id> --amount -75 --dry-run`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := validate.ResourceID(args[0]); err != nil {
			return fmt.Errorf("invalid transaction ID: %w", err)
		}

		jsonStr, _ := cmd.Flags().GetString("json")

		var txn api.SaveTransaction

		if jsonStr != "" {
			if err := parseJSONPayload(jsonStr, &txn); err != nil {
				return err
			}
		} else {
			var err error
			txn, err = buildSaveTransactionFromFlags(cmd)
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
		if txn.Date != "" {
			if err := validate.Date(txn.Date); err != nil {
				return err
			}
		}
		if err := validateOptionalTxnFields(txn.PayeeName, txn.Memo, txn.CategoryID, txn.PayeeID); err != nil {
			return err
		}

		if isDryRun(cmd) {
			return outputDryRun(cmd, "PUT", "transaction update", txn)
		}

		client, budgetID, err := newClient(cmd)
		if err != nil {
			return err
		}

		result, err := client.UpdateTransaction(context.Background(), budgetID, args[0], txn)
		if err != nil {
			return err
		}
		return outputResult(cmd, result)
	},
}

// --- delete ---

var transactionDeleteCmd = &cobra.Command{
	Use:   "delete <transaction-id>",
	Short: "Delete a transaction",
	Long:  `Delete a transaction by ID. Requires confirmation unless --yes is provided.`,
	Example: `  nab transaction delete <id>
  nab transaction delete <id> --yes`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := validate.ResourceID(args[0]); err != nil {
			return fmt.Errorf("invalid transaction ID: %w", err)
		}

		if isDryRun(cmd) {
			return outputDryRun(cmd, "DELETE", "transaction delete", map[string]string{"id": args[0]})
		}

		if !confirmAction(cmd, fmt.Sprintf("Delete transaction %s?", args[0])) {
			return fmt.Errorf("aborted")
		}

		client, budgetID, err := newClient(cmd)
		if err != nil {
			return err
		}

		if err := client.DeleteTransaction(context.Background(), budgetID, args[0]); err != nil {
			return err
		}

		if !isQuiet(cmd) {
			fmt.Fprintf(cmd.OutOrStdout(), "Transaction %s deleted.\n", args[0])
		}
		return nil
	},
}

// --- import ---

var transactionImportCmd = &cobra.Command{
	Use:   "import",
	Short: "Trigger linked account import",
	Long:  `Trigger an import of transactions from linked bank accounts.`,
	Example: `  nab transaction import`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if isDryRun(cmd) {
			return outputDryRun(cmd, "POST", "transaction import", nil)
		}

		client, budgetID, err := newClient(cmd)
		if err != nil {
			return err
		}

		ids, err := client.ImportTransactions(context.Background(), budgetID)
		if err != nil {
			return err
		}

		result := map[string]interface{}{
			"transaction_ids": ids,
			"count":           len(ids),
		}
		return outputResult(cmd, result)
	},
}

// --- helpers ---

// validateOptionalTxnFields validates optional transaction fields when set.
func validateOptionalTxnFields(payeeName, memo, categoryID, payeeID *string) error {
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

// buildSaveTransactionFromFlags constructs a SaveTransaction from command flags.
func buildSaveTransactionFromFlags(cmd *cobra.Command) (api.SaveTransaction, error) {
	var txn api.SaveTransaction

	if cmd.Flags().Changed("account") {
		v, _ := cmd.Flags().GetString("account")
		txn.AccountID = v
	}
	if cmd.Flags().Changed("date") {
		v, _ := cmd.Flags().GetString("date")
		txn.Date = v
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
	if cmd.Flags().Changed("cleared") {
		v, _ := cmd.Flags().GetString("cleared")
		switch v {
		case "cleared", "uncleared", "reconciled":
			txn.Cleared = &v
		default:
			return txn, fmt.Errorf("invalid --cleared %q: must be 'cleared', 'uncleared', or 'reconciled'", v)
		}
	}
	if cmd.Flags().Changed("approved") {
		v, _ := cmd.Flags().GetBool("approved")
		txn.Approved = &v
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

// parseAmountInput parses a human-readable currency amount to milliunits.
// Always interprets as currency: "50" means $50.00, not 50 milliunits.
// For raw milliunits, use the --json flag instead.
func parseAmountInput(s string) (int64, error) {
	return output.ParseAmount(s)
}

func init() {
	rootCmd.AddCommand(transactionCmd)

	// Subcommands.
	transactionCmd.AddCommand(transactionListCmd)
	transactionCmd.AddCommand(transactionGetCmd)
	transactionCmd.AddCommand(transactionCreateCmd)
	transactionCmd.AddCommand(transactionUpdateCmd)
	transactionCmd.AddCommand(transactionDeleteCmd)
	transactionCmd.AddCommand(transactionImportCmd)

	// list flags
	lf := transactionListCmd.Flags()
	lf.String("since", "", "only return transactions on or after this date (YYYY-MM-DD)")
	lf.String("type", "", "filter by type: uncategorized, unapproved")
	lf.String("account", "", "filter by account ID")
	lf.String("category", "", "filter by category ID")
	lf.String("payee", "", "filter by payee ID")
	lf.Bool("since-last", false, "use stored server_knowledge for delta requests (only returns changes since last call)")

	// create/update shared flags
	for _, c := range []*cobra.Command{transactionCreateCmd, transactionUpdateCmd} {
		f := c.Flags()
		f.String("json", "", "full transaction JSON payload")
		f.String("account", "", "account ID")
		f.String("date", "", "transaction date (YYYY-MM-DD)")
		f.String("amount", "", `amount in currency units (e.g. "-50" = -$50.00, "25.12" = $25.12)`)
		f.String("payee", "", "payee name")
		f.String("payee-id", "", "payee ID")
		f.String("category", "", "category ID")
		f.String("memo", "", "transaction memo")
		f.String("cleared", "", "cleared status: cleared, uncleared, reconciled")
		f.Bool("approved", false, "mark transaction as approved")
		f.String("flag", "", "flag color: red, orange, yellow, green, blue, purple")
	}
}
