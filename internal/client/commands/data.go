// Package commands provides data management commands for the GophKeeper client.
package commands

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"strconv"
	"strings"
	"syscall"

	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh/terminal"

	"gophkeeper/internal/client/api"
	"gophkeeper/internal/client/crypto"
	"gophkeeper/internal/shared/types"
)

// addCmd represents the add command
var addCmd = &cobra.Command{
	Use:   "add <type> <name>",
	Short: "Add a new data entry",
	Long: `Add a new data entry of the specified type.

Supported types:
  login     - Login/password pair
  text      - Arbitrary text data
  binary    - Binary file data
  card      - Bank card information`,
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		dataType := args[0]
		name := args[1]

		// Load config and check login
		cfg, err := getConfigWithOverrides(cmd)
		if err != nil {
			return err
		}

		if err := requireLogin(cfg); err != nil {
			return err
		}

		// Get metadata if provided
		metadata, _ := cmd.Flags().GetString("metadata")

		// Create data based on type
		var data interface{}
		switch dataType {
		case "login":
			data, err = createLoginData()
		case "text":
			data, err = createTextData()
		case "binary":
			filename, _ := cmd.Flags().GetString("file")
			data, err = createBinaryData(filename)
		case "card":
			data, err = createCardData()
		default:
			return fmt.Errorf("unsupported data type: %s", dataType)
		}

		if err != nil {
			return err
		}

		// Create crypto instance (we'll need user's password for this)
		fmt.Print("Enter your password to encrypt data: ")
		passwordBytes, err := terminal.ReadPassword(int(syscall.Stdin))
		if err != nil {
			return fmt.Errorf("failed to read password: %w", err)
		}
		fmt.Println()

		// For now, we'll use a dummy salt. In a real implementation,
		// we'd store the user's salt securely or derive it consistently
		salt := []byte("dummy-salt-for-demo-purposes-32b") // 32 bytes
		clientCrypto := crypto.NewClientCrypto(string(passwordBytes), salt)

		// Encrypt data based on type
		var encryptedData []byte
		switch dataType {
		case "login":
			encryptedData, err = clientCrypto.EncryptLoginPassword(data.(types.LoginPasswordData))
		case "text":
			encryptedData, err = clientCrypto.EncryptTextData(data.(types.TextData))
		case "binary":
			encryptedData, err = clientCrypto.EncryptBinaryData(data.(types.BinaryData))
		case "card":
			encryptedData, err = clientCrypto.EncryptBankCardData(data.(types.BankCardData))
		}

		if err != nil {
			return fmt.Errorf("failed to encrypt data: %w", err)
		}

		// Encrypt metadata
		encryptedMetadata, err := clientCrypto.EncryptMetadata(metadata)
		if err != nil {
			return fmt.Errorf("failed to encrypt metadata: %w", err)
		}

		// Create API client and add data
		client := api.NewClient(cfg.ServerURL)
		client.SetToken(cfg.Token)

		req := types.CreateDataRequest{
			Name:     name,
			Type:     types.DataType(dataType),
			Data:     encryptedData,
			Metadata: encryptedMetadata,
		}

		entry, err := client.CreateData(req)
		if err != nil {
			return fmt.Errorf("failed to create data entry: %w", err)
		}

		fmt.Printf("Successfully added %s entry '%s' (ID: %s)\n", dataType, name, entry.ID)
		return nil
	},
}

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all data entries",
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

		// Get all entries
		entries, err := client.ListData()
		if err != nil {
			return fmt.Errorf("failed to list data entries: %w", err)
		}

		if len(entries) == 0 {
			fmt.Println("No data entries found")
			return nil
		}

		// Display entries
		fmt.Printf("%-36s %-20s %-15s %-20s\n", "ID", "Name", "Type", "Created")
		fmt.Println(strings.Repeat("-", 90))

		for _, entry := range entries {
			fmt.Printf("%-36s %-20s %-15s %-20s\n",
				entry.ID.String(),
				truncateString(entry.Name, 20),
				string(entry.Type),
				entry.CreatedAt.Format("2006-01-02 15:04:05"))
		}

		return nil
	},
}

// getCmd represents the get command
var getCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get and decrypt a data entry",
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

		// Create API client
		client := api.NewClient(cfg.ServerURL)
		client.SetToken(cfg.Token)

		// Get entry
		entry, err := client.GetData(entryID)
		if err != nil {
			return fmt.Errorf("failed to get data entry: %w", err)
		}

		// Get password for decryption
		fmt.Print("Enter your password to decrypt data: ")
		passwordBytes, err := terminal.ReadPassword(int(syscall.Stdin))
		if err != nil {
			return fmt.Errorf("failed to read password: %w", err)
		}
		fmt.Println()

		// Create crypto instance
		salt := []byte("dummy-salt-for-demo-purposes-32b") // 32 bytes
		clientCrypto := crypto.NewClientCrypto(string(passwordBytes), salt)

		// Decrypt and display data
		fmt.Printf("\nEntry Details:\n")
		fmt.Printf("ID: %s\n", entry.ID)
		fmt.Printf("Name: %s\n", entry.Name)
		fmt.Printf("Type: %s\n", entry.Type)
		fmt.Printf("Created: %s\n", entry.CreatedAt.Format("2006-01-02 15:04:05"))
		fmt.Printf("Updated: %s\n", entry.UpdatedAt.Format("2006-01-02 15:04:05"))

		// Decrypt metadata
		if entry.Metadata != "" {
			metadata, err := clientCrypto.DecryptMetadata(entry.Metadata)
			if err != nil {
				fmt.Printf("Failed to decrypt metadata: %v\n", err)
			} else if metadata != "" {
				fmt.Printf("Metadata: %s\n", metadata)
			}
		}

		// Decrypt and display data based on type
		switch entry.Type {
		case types.DataTypeLoginPassword:
			data, err := clientCrypto.DecryptLoginPassword(entry.Data)
			if err != nil {
				return fmt.Errorf("failed to decrypt login data: %w", err)
			}
			fmt.Printf("\nLogin: %s\n", data.Login)
			fmt.Printf("Password: %s\n", data.Password)
			if data.URL != "" {
				fmt.Printf("URL: %s\n", data.URL)
			}

		case types.DataTypeText:
			data, err := clientCrypto.DecryptTextData(entry.Data)
			if err != nil {
				return fmt.Errorf("failed to decrypt text data: %w", err)
			}
			fmt.Printf("\nContent:\n%s\n", data.Content)

		case types.DataTypeBinary:
			data, err := clientCrypto.DecryptBinaryData(entry.Data)
			if err != nil {
				return fmt.Errorf("failed to decrypt binary data: %w", err)
			}
			fmt.Printf("\nFilename: %s\n", data.Filename)
			fmt.Printf("Size: %d bytes\n", len(data.Content))
			if data.MimeType != "" {
				fmt.Printf("MIME Type: %s\n", data.MimeType)
			}

			// Ask if user wants to save the file
			fmt.Print("Save file to disk? (y/N): ")
			var response string
			fmt.Scanln(&response)
			if strings.ToLower(response) == "y" || strings.ToLower(response) == "yes" {
				if err := ioutil.WriteFile(data.Filename, data.Content, 0644); err != nil {
					fmt.Printf("Failed to save file: %v\n", err)
				} else {
					fmt.Printf("File saved as %s\n", data.Filename)
				}
			}

		case types.DataTypeBankCard:
			data, err := clientCrypto.DecryptBankCardData(entry.Data)
			if err != nil {
				return fmt.Errorf("failed to decrypt bank card data: %w", err)
			}
			fmt.Printf("\nCard Number: %s\n", data.Number)
			fmt.Printf("Expiry Date: %s\n", data.ExpiryDate)
			fmt.Printf("CVV: %s\n", data.CVV)
			fmt.Printf("Card Holder: %s\n", data.CardHolder)
			if data.BankName != "" {
				fmt.Printf("Bank: %s\n", data.BankName)
			}
		}

		return nil
	},
}

func init() {
	// Add flags
	addCmd.Flags().StringP("metadata", "m", "", "Metadata for the entry")
	addCmd.Flags().StringP("file", "f", "", "File path for binary data")
}

// Helper functions for creating different data types
func createLoginData() (types.LoginPasswordData, error) {
	var data types.LoginPasswordData

	fmt.Print("Login/Username: ")
	fmt.Scanln(&data.Login)

	fmt.Print("Password: ")
	passwordBytes, err := terminal.ReadPassword(int(syscall.Stdin))
	if err != nil {
		return data, fmt.Errorf("failed to read password: %w", err)
	}
	fmt.Println()
	data.Password = string(passwordBytes)

	fmt.Print("URL (optional): ")
	fmt.Scanln(&data.URL)

	return data, nil
}

func createTextData() (types.TextData, error) {
	var data types.TextData

	fmt.Print("Enter text content (end with Ctrl+D):\n")
	content, err := ioutil.ReadAll(os.Stdin)
	if err != nil {
		return data, fmt.Errorf("failed to read text content: %w", err)
	}

	data.Content = string(content)
	return data, nil
}

func createBinaryData(filename string) (types.BinaryData, error) {
	var data types.BinaryData

	if filename == "" {
		fmt.Print("File path: ")
		fmt.Scanln(&filename)
	}

	content, err := ioutil.ReadFile(filename)
	if err != nil {
		return data, fmt.Errorf("failed to read file: %w", err)
	}

	data.Filename = filename
	data.Content = content
	// You could add MIME type detection here

	return data, nil
}

func createCardData() (types.BankCardData, error) {
	var data types.BankCardData

	fmt.Print("Card Number: ")
	fmt.Scanln(&data.Number)

	fmt.Print("Expiry Date (MM/YY): ")
	fmt.Scanln(&data.ExpiryDate)

	fmt.Print("CVV: ")
	cvvBytes, err := terminal.ReadPassword(int(syscall.Stdin))
	if err != nil {
		return data, fmt.Errorf("failed to read CVV: %w", err)
	}
	fmt.Println()
	data.CVV = string(cvvBytes)

	fmt.Print("Card Holder Name: ")
	fmt.Scanln(&data.CardHolder)

	fmt.Print("Bank Name (optional): ")
	fmt.Scanln(&data.BankName)

	return data, nil
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
