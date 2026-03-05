package cmd

import (
	"context"
	"fmt"

	"github.com/pyronic/nab/internal/api"
	"github.com/pyronic/nab/internal/output"
	"github.com/pyronic/nab/internal/validate"
	"github.com/spf13/cobra"
)

var accountCmd = &cobra.Command{
	Use:     "account",
	Short:   "Manage accounts",
	Long:    `List, view, and create YNAB accounts within a budget.`,
	Aliases: []string{"accounts", "acc", "a"},
}

var accountListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List all accounts",
	Long:    `List all accounts in the selected budget.`,
	Aliases: []string{"ls"},
	Example: `  nab account list
  nab account list -o table
  nab account list --fields id,name,balance`,
	RunE: runAccountList,
}

var accountGetCmd = &cobra.Command{
	Use:     "get <id>",
	Short:   "Get a single account",
	Long:    `Get detailed information for a single account by its ID.`,
	Aliases: []string{"show", "view"},
	Example: `  nab account get 12345678-1234-1234-1234-123456789abc`,
	Args:    cobra.ExactArgs(1),
	RunE:    runAccountGet,
}

var accountCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new account",
	Long: `Create a new account in the selected budget.

Provide account details via flags or a JSON payload.`,
	Aliases: []string{"new", "add"},
	Example: `  # Create with flags
  nab account create --name "My Checking" --type checking --balance 1000.00

  # Create with JSON payload
  nab account create --json '{"name": "Savings", "type": "savings", "balance": 50000}'`,
	RunE: runAccountCreate,
}

func init() {
	accountCreateCmd.Flags().String("json", "", "JSON payload for the account")
	accountCreateCmd.Flags().String("name", "", "account name")
	accountCreateCmd.Flags().String("type", "", "account type (checking, savings, cash, creditCard, etc.)")
	accountCreateCmd.Flags().String("balance", "0", "opening balance (e.g. 1000.00 or 1000000 milliunits)")

	accountCmd.AddCommand(accountListCmd)
	accountCmd.AddCommand(accountGetCmd)
	accountCmd.AddCommand(accountCreateCmd)
	rootCmd.AddCommand(accountCmd)
}

func runAccountList(cmd *cobra.Command, args []string) error {
	client, budgetID, err := newClient(cmd)
	if err != nil {
		return err
	}

	accounts, _, err := client.GetAccounts(context.Background(), budgetID, nil)
	if err != nil {
		return fmt.Errorf("fetching accounts: %w", err)
	}

	return outputResult(cmd, accounts)
}

func runAccountGet(cmd *cobra.Command, args []string) error {
	accountID := args[0]
	if err := validate.UUID(accountID); err != nil {
		return fmt.Errorf("invalid account ID: %w", err)
	}

	client, budgetID, err := newClient(cmd)
	if err != nil {
		return err
	}

	account, err := client.GetAccount(context.Background(), budgetID, accountID)
	if err != nil {
		return fmt.Errorf("fetching account: %w", err)
	}

	return outputResult(cmd, account)
}

func runAccountCreate(cmd *cobra.Command, args []string) error {
	var acct api.SaveAccount

	jsonPayload, _ := cmd.Flags().GetString("json")
	if jsonPayload != "" {
		if err := parseJSONPayload(jsonPayload, &acct); err != nil {
			return err
		}
	} else {
		name, _ := cmd.Flags().GetString("name")
		acctType, _ := cmd.Flags().GetString("type")
		balanceStr, _ := cmd.Flags().GetString("balance")

		if name == "" {
			return fmt.Errorf("--name is required (or use --json)")
		}
		if acctType == "" {
			return fmt.Errorf("--type is required (or use --json)")
		}

		balance, err := output.ParseAmount(balanceStr, false)
		if err != nil {
			return fmt.Errorf("invalid balance: %w", err)
		}

		acct = api.SaveAccount{
			Name:    name,
			Type:    acctType,
			Balance: balance,
		}
	}

	if acct.Name == "" {
		return fmt.Errorf("account name is required")
	}

	validAccountTypes := map[string]bool{
		"checking": true, "savings": true, "cash": true, "creditCard": true,
		"lineOfCredit": true, "otherAsset": true, "otherLiability": true,
		"mortgage": true, "autoLoan": true, "studentLoan": true,
		"personalLoan": true, "medicalDebt": true, "otherDebt": true,
	}
	if acct.Type == "" {
		return fmt.Errorf("account type is required")
	}
	if !validAccountTypes[acct.Type] {
		return fmt.Errorf("invalid account type %q", acct.Type)
	}

	if isDryRun(cmd) {
		return outputDryRun(cmd, "POST", "create account", acct)
	}

	if !confirmAction(cmd, fmt.Sprintf("Create account %q?", acct.Name)) {
		return fmt.Errorf("aborted")
	}

	client, budgetID, err := newClient(cmd)
	if err != nil {
		return err
	}

	account, err := client.CreateAccount(context.Background(), budgetID, acct)
	if err != nil {
		return fmt.Errorf("creating account: %w", err)
	}

	return outputResult(cmd, account)
}
