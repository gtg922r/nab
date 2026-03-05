package cmd

import (
	"encoding/json"
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/gtg922r/nab/internal/schema"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var schemaCmd = &cobra.Command{
	Use:   "schema [resource]",
	Short: "Inspect API resource schemas",
	Long: `Show API schema information for nab resources.

With no arguments, lists all available resource schemas.
With a resource name, shows the full schema including fields, endpoints, and examples.`,
	Example: `  nab schema              # list all schemas
  nab schema list          # list all schemas
  nab schema transaction   # show transaction schema
  nab schema account -o table  # show account schema as table`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return runSchemaList(cmd)
		}
		return runSchemaShow(cmd, args[0])
	},
}

var schemaListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all available schemas",
	Long:  `List the names and descriptions of all available API resource schemas.`,
	Example: `  nab schema list
  nab schema list -o table`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runSchemaList(cmd)
	},
}

func runSchemaList(cmd *cobra.Command) error {
	names := schema.List()
	format := viper.GetString("output")

	if format == "table" {
		w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "RESOURCE\tDESCRIPTION")
		fmt.Fprintln(w, "--------\t-----------")
		for _, name := range names {
			s, _ := schema.Get(name)
			desc := ""
			if s != nil {
				desc = s.Description
			}
			fmt.Fprintf(w, "%s\t%s\n", name, desc)
		}
		return w.Flush()
	}

	// JSON or CSV: build a list of summaries.
	type schemaSummary struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	var summaries []schemaSummary
	for _, name := range names {
		s, _ := schema.Get(name)
		desc := ""
		if s != nil {
			desc = s.Description
		}
		summaries = append(summaries, schemaSummary{Name: name, Description: desc})
	}
	return outputResult(cmd, summaries)
}

func runSchemaShow(cmd *cobra.Command, resource string) error {
	s, ok := schema.Get(resource)
	if !ok {
		available := schema.List()
		return fmt.Errorf("unknown schema %q; available: %s", resource, strings.Join(available, ", "))
	}

	format := viper.GetString("output")

	if format == "table" {
		return outputSchemaTable(cmd, s)
	}

	// JSON output: print the full schema.
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return enc.Encode(s)
}

func outputSchemaTable(cmd *cobra.Command, s *schema.Schema) error {
	out := cmd.OutOrStdout()
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)

	// Header.
	fmt.Fprintf(out, "Schema: %s\n", s.Name)
	fmt.Fprintf(out, "%s\n\n", s.Description)

	// Fields.
	if len(s.Fields) > 0 {
		fmt.Fprintln(out, "FIELDS:")
		fmt.Fprintln(w, "  NAME\tTYPE\tNULLABLE\tREAD-ONLY\tDESCRIPTION")
		fmt.Fprintln(w, "  ----\t----\t--------\t---------\t-----------")
		for _, f := range s.Fields {
			nullable := ""
			if f.Nullable {
				nullable = "yes"
			}
			readOnly := ""
			if f.ReadOnly {
				readOnly = "yes"
			}
			fmt.Fprintf(w, "  %s\t%s\t%s\t%s\t%s\n", f.Name, f.Type, nullable, readOnly, f.Description)
		}
		_ = w.Flush()
		fmt.Fprintln(out)
	}

	// Endpoints.
	if len(s.Endpoints) > 0 {
		fmt.Fprintln(out, "ENDPOINTS:")
		w = tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "  METHOD\tPATH\tDESCRIPTION")
		fmt.Fprintln(w, "  ------\t----\t-----------")
		for _, e := range s.Endpoints {
			fmt.Fprintf(w, "  %s\t%s\t%s\n", e.Method, e.Path, e.Description)
		}
		_ = w.Flush()
		fmt.Fprintln(out)
	}

	// Examples.
	if len(s.Examples) > 0 {
		fmt.Fprintln(out, "EXAMPLES:")
		for _, ex := range s.Examples {
			fmt.Fprintf(out, "  # %s\n", ex.Description)
			fmt.Fprintf(out, "  %s\n\n", ex.Command)
		}
	}

	return nil
}

func init() {
	rootCmd.AddCommand(schemaCmd)
	schemaCmd.AddCommand(schemaListCmd)
}
