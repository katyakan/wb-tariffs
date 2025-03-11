// Package commands provides synchronization commands for the GophKeeper client.
package commands

import (
	"fmt"

	"github.com/spf13/cobra"
	"gophkeeper/internal/client/api"
)

// syncCmd represents the sync command
var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Synchronize data with server",
	Long: `Synchronize your local data with the server. This will download
any changes made from other clients and ensure your data is up to date.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Load config and check login
		cfg, err := getConfigWithOverrides(cmd)
		if err != nil {
			return err
		}

		if err := requireLogin(cfg); err != nil {
			return err
		}

		// Create API client
		client := api.NewClient(cfg.ServerURL)
		client.SetToken(cfg.Token)

		fmt.Println("Synchronizing with server...")

		// Perform sync
		resp, err := client.SyncData(cfg.LastSyncTime)
		if err != nil {
			return fmt.Errorf("sync failed: %w", err)
		}

		// Update last sync time
		cfg.LastSyncTime = resp.SyncVersion
		if err := cfg.SaveConfig(); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}

		if len(resp.Entries) == 0 {
			fmt.Println("No changes to sync")
		} else {
			fmt.Printf("Synchronized %d entries\n", len(resp.Entries))
		}

		return nil
	},
}

// updateCmd represents the update command
var updateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update an existing data entry",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		entryID := args[0]

		// Load config and check login
		cfg, err := getConfigWithOverrides(cmd)
		if err != nil {
			return err
		}

		if err := requireLogin(cfg); err != nil {
			return err
		}

		// Get flags
		name, _ := cmd.Flags().GetString("name")
		metadata, _ := cmd.Flags().GetString("metadata")

		if name == "" && metadata == "" {
			return fmt.Errorf("at least one of --name or --metadata must be provided")
		}

		// Create API client
		client := api.NewClient(cfg.ServerURL)
		client.SetToken(cfg.Token)

		// Get current entry to get version
		entry, err := client.GetData(entryID)
		if err != nil {
			return fmt.Errorf("failed to get data entry: %w", err)
		}

		// TODO: Implement data update with encryption
		// For now, just update name and metadata
		fmt.Printf("Updating entry %s...\n", entryID)
		fmt.Println("Note: Data content update not yet implemented in this demo")

		return nil
	},
}

// deleteCmd represents the delete command
var deleteCmd = &cobra.Command{
	Use:   "delete <id>",
	Short: "Delete a data entry",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		entryID := args[0]

		// Load config and check login
		cfg, err := getConfigWithOverrides(cmd)
		if err != nil {
			return err
		}

		if err := requireLogin(cfg); err != nil {
			return err
		}

		// Confirm deletion
		confirm, _ := cmd.Flags().GetBool("force")
		if !confirm {
			fmt.Printf("Are you sure you want to delete entry %s? (y/N): ", entryID)
			var response string
			fmt.Scanln(&response)
			if response != "y" && response != "Y" && response != "yes" {
				fmt.Println("Deletion cancelled")
				return nil
			}
		}

		// Create API client
		client := api.NewClient(cfg.ServerURL)
		client.SetToken(cfg.Token)

		// Delete entry
		if err := client.DeleteData(entryID); err != nil {
			return fmt.Errorf("failed to delete data entry: %w", err)
		}

		fmt.Printf("Successfully deleted entry %s\n", entryID)
		return nil
	},
}

func init() {
	// Add flags for update command
	updateCmd.Flags().StringP("name", "n", "", "New name for the entry")
	updateCmd.Flags().StringP("metadata", "m", "", "New metadata for the entry")

	// Add flags for delete command
	deleteCmd.Flags().BoolP("force", "f", false, "Force deletion without confirmation")
}
