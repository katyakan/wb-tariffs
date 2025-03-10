// Package commands provides authentication commands for the GophKeeper client.
package commands

import (
	"fmt"
	"syscall"

	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh/terminal"

	"gophkeeper/internal/client/api"
)


var registerCmd = &cobra.Command{
	Use:   "register <username>",
	Short: "Register a new user account",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		username := args[0]


		fmt.Print("Enter password: ")
		passwordBytes, err := terminal.ReadPassword(int(syscall.Stdin))
		if err != nil {
			return fmt.Errorf("failed to read password: %w", err)
		}
		fmt.Println()

		fmt.Print("Confirm password: ")
		confirmBytes, err := terminal.ReadPassword(int(syscall.Stdin))
		if err != nil {
			return fmt.Errorf("failed to read password confirmation: %w", err)
		}
		fmt.Println()

		password := string(passwordBytes)
		confirm := string(confirmBytes)

		if password != confirm {
			return fmt.Errorf("passwords do not match")
		}

		if len(password) < 8 {
			return fmt.Errorf("password must be at least 8 characters long")
		}

	
		cfg, err := getConfigWithOverrides(cmd)
		if err != nil {
			return err
		}

		
		client := api.NewClient(cfg.ServerURL)

		
		resp, err := client.Register(username, password)
		if err != nil {
			return fmt.Errorf("registration failed: %w", err)
		}

	
		cfg.Token = resp.Token
		cfg.Username = resp.User.Username
		if err := cfg.SaveConfig(); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}

		fmt.Printf("Successfully registered and logged in as %s\n", username)
		return nil
	},
}


var loginCmd = &cobra.Command{
	Use:   "login <username>",
	Short: "Login to your account",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		username := args[0]

	
		fmt.Print("Enter password: ")
		passwordBytes, err := terminal.ReadPassword(int(syscall.Stdin))
		if err != nil {
			return fmt.Errorf("failed to read password: %w", err)
		}
		fmt.Println()

		password := string(passwordBytes)

	
		cfg, err := getConfigWithOverrides(cmd)
		if err != nil {
			return err
		}

	
		client := api.NewClient(cfg.ServerURL)

	
		resp, err := client.Login(username, password)
		if err != nil {
			return fmt.Errorf("login failed: %w", err)
		}

	
		cfg.Token = resp.Token
		cfg.Username = resp.User.Username
		if err := cfg.SaveConfig(); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}

		fmt.Printf("Successfully logged in as %s\n", username)
		return nil
	},
}


var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Logout from your account",
	RunE: func(cmd *cobra.Command, args []string) error {
		
		cfg, err := getConfigWithOverrides(cmd)
		if err != nil {
			return err
		}

		if !cfg.IsLoggedIn() {
			fmt.Println("Not logged in")
			return nil
		}

		username := cfg.Username

		
		cfg.Logout()
		if err := cfg.SaveConfig(); err != nil {
			return fmt.Errorf("failed to save config: %w", err)
		}

		fmt.Printf("Successfully logged out %s\n", username)
		return nil
	},
}
