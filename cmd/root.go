// Package cmd defines the CLI commands for nab.
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// version is set via ldflags at build time:
//
//	go build -ldflags "-X github.com/gtg922r/nab/cmd.version=1.2.3"
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

// rootCmd is the base command when called without any subcommands.
var rootCmd = &cobra.Command{
	Use:   "nab",
	Short: "A CLI for the YNAB budget API",
	Long: `nab is a command-line client for the You Need A Budget (YNAB) API.
It provides fast, scriptable access to budgets, accounts, transactions,
categories, and payees.`,
	Version:       version,
	Annotations: map[string]string{
		"commit": commit,
		"date":   date,
	},
	SilenceUsage:  true,
	SilenceErrors: true,
}

// versionCmd provides detailed version information.
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print detailed version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Fprintf(cmd.OutOrStdout(), "nab %s (commit: %s, built: %s)\n", version, commit, date)
	},
}

// Execute runs the root command. Called from main.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(versionCmd)
	cobra.OnInitialize(initConfig)

	pf := rootCmd.PersistentFlags()

	// Budget selection.
	pf.StringP("budget", "b", "last-used", "budget ID or 'last-used'")

	// Output formatting.
	pf.StringP("output", "o", "json", "output format: json, table, csv")
	pf.String("fields", "", "comma-separated list of fields to include in output")

	// Behaviour modifiers.
	pf.Bool("dry-run", false, "show what would be done without making changes")
	pf.BoolP("yes", "y", false, "skip confirmation prompts")
	pf.BoolP("quiet", "q", false, "suppress non-essential output")
	pf.BoolP("verbose", "v", false, "enable verbose/debug output")
	pf.Bool("no-color", false, "disable colored output")

	// Config file override.
	pf.String("config", "", "config file (default ~/.config/nab/config.toml)")

	// Bind flags to viper keys so they can also come from config/env.
	_ = viper.BindPFlag("budget", pf.Lookup("budget"))
	_ = viper.BindPFlag("output", pf.Lookup("output"))
	_ = viper.BindPFlag("fields", pf.Lookup("fields"))
	_ = viper.BindPFlag("dry_run", pf.Lookup("dry-run"))
	_ = viper.BindPFlag("yes", pf.Lookup("yes"))
	_ = viper.BindPFlag("quiet", pf.Lookup("quiet"))
	_ = viper.BindPFlag("verbose", pf.Lookup("verbose"))
	_ = viper.BindPFlag("no_color", pf.Lookup("no-color"))
}

// initConfig reads in the config file and environment variables.
func initConfig() {
	if cfgFile, _ := rootCmd.Flags().GetString("config"); cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		cfgDir, err := os.UserConfigDir()
		if err == nil {
			viper.AddConfigPath(fmt.Sprintf("%s/nab", cfgDir))
		}
		viper.SetConfigName("config")
		viper.SetConfigType("toml")
	}

	// Environment variable bindings.
	// YNAB_ACCESS_TOKEN is the canonical env var for the API token.
	_ = viper.BindEnv("access_token", "YNAB_ACCESS_TOKEN")
	// NAB_BUDGET and NAB_OUTPUT follow the NAB_ prefix convention.
	_ = viper.BindEnv("budget", "NAB_BUDGET")
	_ = viper.BindEnv("output", "NAB_OUTPUT")

	// Read config file if present; ignore "not found" errors but warn on parse errors.
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			fmt.Fprintf(os.Stderr, "Warning: failed to parse config file: %v\n", err)
		}
	}
}
