package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestJWTManager_Generate(t *testing.T) {
	secretKey := "test-secret-key"
	tokenDuration := time.Hour
	manager := NewJWTManager(secretKey, tokenDuration)

	userID := uuid.New()
	username := "testuser"

	token, expiresAt, err := manager.Generate(userID, username)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if token == "" {
		t.Error("Generated token should not be empty")
	}

	if expiresAt.Before(time.Now()) {
		t.Error("Token should not be expired immediately after generation")
	}

	expectedExpiry := time.Now().Add(tokenDuration)
	if expiresAt.After(expectedExpiry.Add(time.Minute)) || expiresAt.Before(expectedExpiry.Add(-time.Minute)) {
		t.Error("Token expiry time is not within expected range")
	}
}

func TestJWTManager_Verify(t *testing.T) {
	secretKey := "test-secret-key"
	tokenDuration := time.Hour
	manager := NewJWTManager(secretKey, tokenDuration)

	userID := uuid.New()
	username := "testuser"

	// Generate token
	token, _, err := manager.Generate(userID, username)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	// Verify token
	claims, err := manager.Verify(token)
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}

	if claims.UserID != userID {
		t.Errorf("Expected UserID %s, got %s", userID, claims.UserID)
	}

	if claims.Username != username {
		t.Errorf("Expected Username %s, got %s", username, claims.Username)
	}

	if claims.Issuer != "gophkeeper" {
		t.Errorf("Expected Issuer 'gophkeeper', got %s", claims.Issuer)
	}

	if claims.Subject != userID.String() {
		t.Errorf("Expected Subject %s, got %s", userID.String(), claims.Subject)
	}
}

func TestJWTManager_VerifyInvalidToken(t *testing.T) {
	secretKey := "test-secret-key"
	tokenDuration := time.Hour
	manager := NewJWTManager(secretKey, tokenDuration)

	// Test with invalid token
	_, err := manager.Verify("invalid.token.here")
	if err == nil {
		t.Error("Verify should fail with invalid token")
	}

	// Test with empty token
	_, err = manager.Verify("")
	if err == nil {
		t.Error("Verify should fail with empty token")
	}
}

func TestJWTManager_VerifyWithWrongSecret(t *testing.T) {
	secretKey1 := "test-secret-key-1"
	secretKey2 := "test-secret-key-2"
	tokenDuration := time.Hour

	manager1 := NewJWTManager(secretKey1, tokenDuration)
	manager2 := NewJWTManager(secretKey2, tokenDuration)

	userID := uuid.New()
	username := "testuser"

	// Generate token with first manager
	token, _, err := manager1.Generate(userID, username)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	// Try to verify with second manager (different secret)
	_, err = manager2.Verify(token)
	if err == nil {
		t.Error("Verify should fail with wrong secret key")
	}
}

func TestJWTManager_VerifyExpiredToken(t *testing.T) {
	secretKey := "test-secret-key"
	tokenDuration := time.Millisecond // Very short duration
	manager := NewJWTManager(secretKey, tokenDuration)

	userID := uuid.New()
	username := "testuser"

	// Generate token
	token, _, err := manager.Generate(userID, username)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	// Wait for token to expire
	time.Sleep(time.Millisecond * 10)

	// Try to verify expired token
	_, err = manager.Verify(token)
	if err == nil {
		t.Error("Verify should fail with expired token")
	}
}

func TestJWTManager_GenerateConsistentClaims(t *testing.T) {
	secretKey := "test-secret-key"
	tokenDuration := time.Hour
	manager := NewJWTManager(secretKey, tokenDuration)

	userID := uuid.New()
	username := "testuser"

	// Generate multiple tokens for the same user
	token1, _, err := manager.Generate(userID, username)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	token2, _, err := manager.Generate(userID, username)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	// Tokens should be different (due to different issued times)
	if token1 == token2 {
		t.Error("Different token generations should produce different tokens")
	}

	// But claims should be consistent
	claims1, err := manager.Verify(token1)
	if err != nil {
		t.Fatalf("Verify token1 failed: %v", err)
	}

	claims2, err := manager.Verify(token2)
	if err != nil {
		t.Fatalf("Verify token2 failed: %v", err)
	}

	if claims1.UserID != claims2.UserID {
		t.Error("UserID should be consistent across tokens")
	}

	if claims1.Username != claims2.Username {
		t.Error("Username should be consistent across tokens")
	}
}

func BenchmarkJWTManager_Generate(b *testing.B) {
	secretKey := "test-secret-key"
	tokenDuration := time.Hour
	manager := NewJWTManager(secretKey, tokenDuration)

	userID := uuid.New()
	username := "testuser"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, err := manager.Generate(userID, username)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkJWTManager_Verify(b *testing.B) {
	secretKey := "test-secret-key"
	tokenDuration := time.Hour
	manager := NewJWTManager(secretKey, tokenDuration)

	userID := uuid.New()
	username := "testuser"

	token, _, err := manager.Generate(userID, username)
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := manager.Verify(token)
		if err != nil {
			b.Fatal(err)
		}
	}
}
