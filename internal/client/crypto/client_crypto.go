package crypto

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"

	"gophkeeper/internal/shared/crypto"
	"gophkeeper/internal/shared/types"
)


type ClientCrypto struct {
	masterKey []byte
}


func NewClientCrypto(password string, salt []byte) *ClientCrypto {
	masterKey := crypto.DeriveKey(password, salt)
	return &ClientCrypto{
		masterKey: masterKey,
	}
}


func (c *ClientCrypto) EncryptLoginPassword(data types.LoginPasswordData) ([]byte, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal login password data: %w", err)
	}

	return crypto.Encrypt(jsonData, c.masterKey)
}


func (c *ClientCrypto) DecryptLoginPassword(encryptedData []byte) (*types.LoginPasswordData, error) {
	decryptedData, err := crypto.Decrypt(encryptedData, c.masterKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt login password data: %w", err)
	}

	var data types.LoginPasswordData
	if err := json.Unmarshal(decryptedData, &data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal login password data: %w", err)
	}

	return &data, nil
}

func (c *ClientCrypto) EncryptTextData(data types.TextData) ([]byte, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal text data: %w", err)
	}

	return crypto.Encrypt(jsonData, c.masterKey)
}


func (c *ClientCrypto) DecryptTextData(encryptedData []byte) (*types.TextData, error) {
	decryptedData, err := crypto.Decrypt(encryptedData, c.masterKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt text data: %w", err)
	}

	var data types.TextData
	if err := json.Unmarshal(decryptedData, &data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal text data: %w", err)
	}

	return &data, nil
}


func (c *ClientCrypto) EncryptBinaryData(data types.BinaryData) ([]byte, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal binary data: %w", err)
	}

	return crypto.Encrypt(jsonData, c.masterKey)
}


func (c *ClientCrypto) DecryptBinaryData(encryptedData []byte) (*types.BinaryData, error) {
	decryptedData, err := crypto.Decrypt(encryptedData, c.masterKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt binary data: %w", err)
	}

	var data types.BinaryData
	if err := json.Unmarshal(decryptedData, &data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal binary data: %w", err)
	}

	return &data, nil
}

func (c *ClientCrypto) EncryptBankCardData(data types.BankCardData) ([]byte, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal bank card data: %w", err)
	}

	return crypto.Encrypt(jsonData, c.masterKey)
}


func (c *ClientCrypto) DecryptBankCardData(encryptedData []byte) (*types.BankCardData, error) {
	decryptedData, err := crypto.Decrypt(encryptedData, c.masterKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt bank card data: %w", err)
	}

	var data types.BankCardData
	if err := json.Unmarshal(decryptedData, &data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal bank card data: %w", err)
	}

	return &data, nil
}

func (c *ClientCrypto) EncryptMetadata(metadata string) (string, error) {
	if metadata == "" {
		return "", nil
	}

	encryptedData, err := crypto.Encrypt([]byte(metadata), c.masterKey)
	if err != nil {
		return "", fmt.Errorf("failed to encrypt metadata: %w", err)
	}

	return string(encryptedData), nil
}


func (c *ClientCrypto) DecryptMetadata(encryptedMetadata string) (string, error) {
	if encryptedMetadata == "" {
		return "", nil
	}

	decryptedData, err := crypto.Decrypt([]byte(encryptedMetadata), c.masterKey)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt metadata: %w", err)
	}

	return string(decryptedData), nil
}


func GenerateUserSalt() ([]byte, error) {
	salt := make([]byte, crypto.SaltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, fmt.Errorf("failed to generate user salt: %w", err)
	}
	return salt, nil
}


func DeriveUserKey(password string, salt []byte) []byte {
	return crypto.DeriveKey(password, salt)
}
