package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/gtg922r/nab/internal/api"
	"github.com/gtg922r/nab/internal/config"
	"github.com/gtg922r/nab/internal/output"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// newClient creates an API client and returns the resolved budget ID.
// The cmd parameter is accepted for consistency but flags are read from viper.
func newClient(cmd *cobra.Command) (*api.Client, string, error) {
	token := config.GetToken()
	if token == "" {
		return nil, "", fmt.Errorf("no access token configured; run 'nab auth setup' or set YNAB_ACCESS_TOKEN")
	}

	budgetID := getBudgetID()

	var opts []api.ClientOption
	if budgetID != "" {
		opts = append(opts, api.WithBudget(budgetID))
	}
	return api.NewClient(token, opts...), budgetID, nil
}

// getBudgetID returns the budget ID from --budget flag, env, or config default.
func getBudgetID() string {
	return viper.GetString("budget")
}

// outputResult formats and outputs data using the configured formatter.
// The cmd parameter is accepted for consistency (output goes to cmd.OutOrStdout).
func outputResult(cmd *cobra.Command, data interface{}) error {
	return outputResultWithMeta(cmd, data, nil)
}

// outputResultWithMeta formats and outputs data with optional metadata.
func outputResultWithMeta(cmd *cobra.Command, data interface{}, meta map[string]interface{}) error {
	fmtStr := viper.GetString("output")
	fieldsRaw := viper.GetString("fields")
	noColor := viper.GetBool("no_color")

	var fields []string
	if fieldsRaw != "" {
		for _, f := range strings.Split(fieldsRaw, ",") {
			f = strings.TrimSpace(f)
			if f != "" {
				fields = append(fields, f)
			}
		}
	}

	var opts []output.Option
	switch output.Format(fmtStr) {
	case output.FormatTable, output.FormatCSV, output.FormatJSON, output.FormatNDJSON:
		opts = append(opts, output.WithFormat(output.Format(fmtStr)))
	default:
		opts = append(opts, output.WithFormat(output.FormatJSON))
	}
	if len(fields) > 0 {
		opts = append(opts, output.WithFields(fields))
	}
	if noColor {
		opts = append(opts, output.WithNoColor(true))
	}
	opts = append(opts, output.WithHumanAmounts(true))

	w := cmd.OutOrStdout()
	f := output.New(w, opts...)
	if meta != nil {
		return f.OutputWithMeta(data, meta)
	}
	return f.Output(data)
}

// maskToken masks a token for safe display.
//   - 0 chars: "(not set)"
//   - 1-4 chars: all stars
//   - 5-8 chars: first 1 + stars + last 1
//   - 9+ chars: first 4 + stars + last 4
func maskToken(token string) string {
	n := len(token)
	switch {
	case n == 0:
		return "(not set)"
	case n <= 4:
		return strings.Repeat("*", n)
	case n <= 8:
		return token[:1] + strings.Repeat("*", n-2) + token[n-1:]
	default:
		return token[:4] + strings.Repeat("*", n-8) + token[n-4:]
	}
}

// confirmAction asks for user confirmation. Returns true if --yes flag is set
// or the user types "y" or "yes".
func confirmAction(cmd *cobra.Command, prompt string) bool {
	if viper.GetBool("yes") {
		return true
	}
	fmt.Fprintf(cmd.ErrOrStderr(), "%s [y/N]: ", prompt)
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToLower(input))
	return input == "y" || input == "yes"
}

// isDryRun checks if the --dry-run flag is set.
func isDryRun(cmd *cobra.Command) bool {
	return viper.GetBool("dry_run")
}

// outputDryRun prints a dry-run summary of what would be sent to the API.
func outputDryRun(cmd *cobra.Command, method, description string, payload interface{}) error {
	out := cmd.ErrOrStderr()
	fmt.Fprintf(out, "dry-run: %s %s\n", method, description)
	if payload != nil {
		data, err := json.MarshalIndent(payload, "", "  ")
		if err == nil {
			fmt.Fprintf(out, "payload:\n%s\n", string(data))
		}
	}
	return nil
}

// isQuiet returns true if the --quiet flag is set.
func isQuiet(cmd *cobra.Command) bool {
	return viper.GetBool("quiet")
}

// parseJSONPayload unmarshals a JSON string into the target.
func parseJSONPayload(jsonStr string, target interface{}) error {
	if err := json.Unmarshal([]byte(jsonStr), target); err != nil {
		return fmt.Errorf("invalid JSON payload: %w", err)
	}
	return nil
}
