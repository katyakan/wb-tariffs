package crypto

import (
	"bytes"
	"testing"
)

func TestDeriveKey(t *testing.T) {
	password := "testpassword"
	salt := []byte("testsalt12345678901234567890123")

	key1 := DeriveKey(password, salt)
	key2 := DeriveKey(password, salt)

	if len(key1) != KeySize {
		t.Errorf("Expected key size %d, got %d", KeySize, len(key1))
	}

	if !bytes.Equal(key1, key2) {
		t.Error("DeriveKey should produce consistent results")
	}

	// Different password should produce different key
	key3 := DeriveKey("differentpassword", salt)
	if bytes.Equal(key1, key3) {
		t.Error("Different passwords should produce different keys")
	}

	// Different salt should produce different key
	differentSalt := []byte("differentsalt1234567890123456")
	key4 := DeriveKey(password, differentSalt)
	if bytes.Equal(key1, key4) {
		t.Error("Different salts should produce different keys")
	}
}

func TestGenerateSalt(t *testing.T) {
	salt1, err := GenerateSalt()
	if err != nil {
		t.Fatalf("GenerateSalt failed: %v", err)
	}

	if len(salt1) != SaltSize {
		t.Errorf("Expected salt size %d, got %d", SaltSize, len(salt1))
	}

	salt2, err := GenerateSalt()
	if err != nil {
		t.Fatalf("GenerateSalt failed: %v", err)
	}

	if bytes.Equal(salt1, salt2) {
		t.Error("GenerateSalt should produce unique salts")
	}
}

func TestEncryptDecrypt(t *testing.T) {
	key := make([]byte, KeySize)
	copy(key, "testkeyfortesting1234567890123456")

	testData := []byte("Hello, World! This is test data for encryption.")

	// Test encryption
	ciphertext, err := Encrypt(testData, key)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}

	if len(ciphertext) <= len(testData) {
		t.Error("Ciphertext should be longer than plaintext due to nonce")
	}

	// Test decryption
	decrypted, err := Decrypt(ciphertext, key)
	if err != nil {
		t.Fatalf("Decrypt failed: %v", err)
	}

	if !bytes.Equal(testData, decrypted) {
		t.Error("Decrypted data doesn't match original")
	}
}

func TestEncryptDecryptWithWrongKey(t *testing.T) {
	key1 := make([]byte, KeySize)
	key2 := make([]byte, KeySize)
	copy(key1, "testkeyfortesting1234567890123456")
	copy(key2, "differentkey4testing123456789012345")

	testData := []byte("Hello, World!")

	ciphertext, err := Encrypt(testData, key1)
	if err != nil {
		t.Fatalf("Encrypt failed: %v", err)
	}

	// Try to decrypt with wrong key
	_, err = Decrypt(ciphertext, key2)
	if err == nil {
		t.Error("Decrypt should fail with wrong key")
	}
}

func TestEncryptDecryptInvalidKeySize(t *testing.T) {
	shortKey := []byte("short")
	testData := []byte("test data")

	_, err := Encrypt(testData, shortKey)
	if err == nil {
		t.Error("Encrypt should fail with invalid key size")
	}

	_, err = Decrypt(testData, shortKey)
	if err == nil {
		t.Error("Decrypt should fail with invalid key size")
	}
}

func TestDecryptInvalidCiphertext(t *testing.T) {
	key := make([]byte, KeySize)
	copy(key, "testkeyfortesting1234567890123456")

	// Test with too short ciphertext
	shortCiphertext := []byte("short")
	_, err := Decrypt(shortCiphertext, key)
	if err == nil {
		t.Error("Decrypt should fail with too short ciphertext")
	}

	// Test with corrupted ciphertext
	validCiphertext, _ := Encrypt([]byte("test"), key)
	corruptedCiphertext := make([]byte, len(validCiphertext))
	copy(corruptedCiphertext, validCiphertext)
	corruptedCiphertext[len(corruptedCiphertext)-1] ^= 0xFF // Flip last byte

	_, err = Decrypt(corruptedCiphertext, key)
	if err == nil {
		t.Error("Decrypt should fail with corrupted ciphertext")
	}
}

func TestHashPassword(t *testing.T) {
	password := "testpassword"
	salt := []byte("testsalt")

	hash1 := HashPassword(password, salt)
	hash2 := HashPassword(password, salt)

	if !bytes.Equal(hash1, hash2) {
		t.Error("HashPassword should produce consistent results")
	}

	// Different password should produce different hash
	hash3 := HashPassword("differentpassword", salt)
	if bytes.Equal(hash1, hash3) {
		t.Error("Different passwords should produce different hashes")
	}

	// Different salt should produce different hash
	hash4 := HashPassword(password, []byte("differentsalt"))
	if bytes.Equal(hash1, hash4) {
		t.Error("Different salts should produce different hashes")
	}
}

func TestGenerateRandomBytes(t *testing.T) {
	length := 32

	bytes1, err := GenerateRandomBytes(length)
	if err != nil {
		t.Fatalf("GenerateRandomBytes failed: %v", err)
	}

	if len(bytes1) != length {
		t.Errorf("Expected length %d, got %d", length, len(bytes1))
	}

	bytes2, err := GenerateRandomBytes(length)
	if err != nil {
		t.Fatalf("GenerateRandomBytes failed: %v", err)
	}

	if bytes.Equal(bytes1, bytes2) {
		t.Error("GenerateRandomBytes should produce unique results")
	}
}

func BenchmarkEncrypt(b *testing.B) {
	key := make([]byte, KeySize)
	copy(key, "testkeyfortesting1234567890123456")
	data := make([]byte, 1024) // 1KB test data

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := Encrypt(data, key)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkDecrypt(b *testing.B) {
	key := make([]byte, KeySize)
	copy(key, "testkeyfortesting1234567890123456")
	data := make([]byte, 1024) // 1KB test data

	ciphertext, err := Encrypt(data, key)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := Decrypt(ciphertext, key)
		if err != nil {
			b.Fatal(err)
		}
	}
}
