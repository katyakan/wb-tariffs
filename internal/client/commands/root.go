// Package commands provides CLI commands for the GophKeeper client.
package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"gophkeeper/internal/client/config"
)

// Build information (set by build flags)
var (
	Version   = "dev"
	BuildTime = "unknown"
	GitCommit = "unknown"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "gophkeeper",
	Short: "GophKeeper - Secure Password Manager",
	Long: `GophKeeper is a secure client-server password manager that allows you to
safely store and synchronize your private data including passwords, text data,
binary files, and bank card information.

All data is encrypted client-side before being sent to the server, ensuring
that only you can access your information.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().StringP("server", "s", "", "Server URL (default from config)")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "Verbose output")

	// Add subcommands
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(registerCmd)
	rootCmd.AddCommand(loginCmd)
	rootCmd.AddCommand(logoutCmd)
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(getCmd)
	rootCmd.AddCommand(updateCmd)
	rootCmd.AddCommand(deleteCmd)
	rootCmd.AddCommand(syncCmd)
}

// versionCmd represents the version command
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("GophKeeper Client %s\n", Version)
		fmt.Printf("Build Time: %s\n", BuildTime)
		fmt.Printf("Git Commit: %s\n", GitCommit)
	},
}

// getConfigWithOverrides loads config and applies command-line overrides
func getConfigWithOverrides(cmd *cobra.Command) (*config.Config, error) {
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	// Override server URL if provided
	if serverURL, _ := cmd.Flags().GetString("server"); serverURL != "" {
		cfg.ServerURL = serverURL
	}

	return cfg, nil
}

// requireLogin checks if user is logged in
func requireLogin(cfg *config.Config) error {
	if !cfg.IsLoggedIn() {
		return fmt.Errorf("not logged in. Please run 'gophkeeper login' first")
	}
	return nil
}
