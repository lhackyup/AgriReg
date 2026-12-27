package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestReadOnlyCannotChangePassword(t *testing.T) {
	reqBody, _ := json.Marshal(map[string]string{
		"password": "newpassword123",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/change-password", bytes.NewReader(reqBody))

	// Attach read_only user to context
	authUser := AuthenticatedUser{
		UserID:  "test-demo-user-id",
		Role:    "read_only",
		FarmIDs: []string{},
	}
	ctx := context.WithValue(req.Context(), UserContextKey, authUser)
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	HandleChangePassword(rr, req)

	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected status 403 Forbidden for read_only user changing password, got %d", rr.Code)
	}
}

func TestCheckFarmAccessReadOnly(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/treatments", nil)

	// 1. read_only user without farm associations must be denied cross-tenant access
	unassignedUser := AuthenticatedUser{
		UserID:  "test-unassigned-readonly",
		Role:    "read_only",
		FarmIDs: []string{},
	}
	reqUnassigned := req.WithContext(context.WithValue(req.Context(), UserContextKey, unassignedUser))
	if _, err := checkFarmAccess(reqUnassigned, "any-farm-id", []string{"admin", "owner", "operator", "read_only"}); err == nil {
		t.Fatalf("expected read_only user with empty farmIDs to be denied cross-tenant access")
	}

	// 2. read_only user with explicit farm association can read only their farm
	assignedUser := AuthenticatedUser{
		UserID:  "test-demo-user-id",
		Role:    "read_only",
		FarmIDs: []string{"farm-1"},
	}
	reqAssigned := req.WithContext(context.WithValue(req.Context(), UserContextKey, assignedUser))

	if _, err := checkFarmAccess(reqAssigned, "farm-1", []string{"admin", "owner", "operator", "read_only"}); err != nil {
		t.Fatalf("expected read_only user to pass read access for assigned farm, got error: %v", err)
	}
	if _, err := checkFarmAccess(reqAssigned, "other-farm", []string{"admin", "owner", "operator", "read_only"}); err == nil {
		t.Fatalf("expected read_only user to be denied read access for unassigned farm")
	}

	// Mutating (POST/PUT/DELETE allowed roles do NOT include read_only)
	if _, err := checkFarmAccess(reqAssigned, "farm-1", []string{"admin", "owner", "operator"}); err == nil {
		t.Fatalf("expected read_only user to be denied write access, but passed")
	}
}

func TestJWTSigningAndVerification(t *testing.T) {
	// Set test key
	SetJWTKeyForTest([]byte("test_secret_key_at_least_32_bytes_long_123456"))

	tokenStr, err := GenerateJWT("user-123", "admin", []string{"farm-1"}, false)
	if err != nil {
		t.Fatalf("GenerateJWT failed: %v", err)
	}

	claims, err := VerifyJWT(tokenStr)
	if err != nil {
		t.Fatalf("VerifyJWT failed: %v", err)
	}

	if claims.UserID != "user-123" || claims.Role != "admin" {
		t.Fatalf("Claims mismatch: got %+v", claims)
	}

	// Verify that tampering fails
	tamperedToken := tokenStr + "tampered"
	_, err = VerifyJWT(tamperedToken)
	if err == nil {
		t.Fatalf("expected tampered token to fail verification")
	}
}

func TestHandleUsersRolePermissions(t *testing.T) {
	// 1. Unauthenticated request should fail 401
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	rr := httptest.NewRecorder()
	HandleUsers(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized for missing auth context, got %d", rr.Code)
	}

	// 2. Operator or read_only role should fail 403 Forbidden
	for _, role := range []string{"operator", "read_only"} {
		req = httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
		ctx := context.WithValue(req.Context(), UserContextKey, AuthenticatedUser{
			UserID:  "test-user-id",
			Role:    role,
			FarmIDs: []string{"farm-1"},
		})
		rr = httptest.NewRecorder()
		HandleUsers(rr, req.WithContext(ctx))
		if rr.Code != http.StatusForbidden {
			t.Fatalf("expected 403 Forbidden for role %s accessing HandleUsers, got %d", role, rr.Code)
		}
	}
}

func TestSMTPTLSConfigValidation(t *testing.T) {
	// 1. By default, TLS verification must be strictly enabled (InsecureSkipVerify == false)
	cfg := getTLSConfig("smtp.example.com")
	if cfg.InsecureSkipVerify {
		t.Fatalf("expected InsecureSkipVerify to be false by default")
	}
	if cfg.ServerName != "smtp.example.com" {
		t.Fatalf("expected ServerName to be smtp.example.com, got %s", cfg.ServerName)
	}
	if cfg.MinVersion != 0x0303 { // tls.VersionTLS12 is 0x0303
		t.Fatalf("expected MinVersion to be TLS 1.2 (0x0303), got %x", cfg.MinVersion)
	}
}

func TestCryptoHelperEncryptDecrypt(t *testing.T) {
	os.Setenv("JWT_SECRET", "super_secret_test_key_for_aes_encryption_12345")
	InitJWTKey()

	plain := "my_smtp_secret_password_!@#$"
	encrypted, err := EncryptSecret(plain)
	if err != nil {
		t.Fatalf("unexpected encrypt error: %v", err)
	}

	if !strings.HasPrefix(encrypted, "enc:v1:") {
		t.Fatalf("expected prefix 'enc:v1:', got %s", encrypted)
	}

	decrypted, err := DecryptSecret(encrypted)
	if err != nil {
		t.Fatalf("unexpected decrypt error: %v", err)
	}

	if decrypted != plain {
		t.Fatalf("decrypted %s does not match plaintext %s", decrypted, plain)
	}

	// Test backward compatibility with unencrypted string
	legacy := "legacy_unencrypted_password"
	decryptedLegacy, err := DecryptSecret(legacy)
	if err != nil {
		t.Fatalf("unexpected decrypt legacy error: %v", err)
	}
	if decryptedLegacy != legacy {
		t.Fatalf("expected %s, got %s", legacy, decryptedLegacy)
	}
}

func TestLoginRateLimiter(t *testing.T) {
	limiter := NewLoginRateLimiter(3, 100*time.Millisecond, 500*time.Millisecond)
	key := "testuser@example.com"

	// Initially allowed
	if !limiter.IsAllowed(key) {
		t.Fatalf("expected key to be initially allowed")
	}

	// 2 failures -> still allowed
	limiter.RecordFailure(key)
	limiter.RecordFailure(key)
	if !limiter.IsAllowed(key) {
		t.Fatalf("expected key to be allowed after 2 failures (<3)")
	}

	// 3rd failure -> locked out
	limiter.RecordFailure(key)
	if limiter.IsAllowed(key) {
		t.Fatalf("expected key to be locked out after 3 failures")
	}

	// Record success resets
	limiter.RecordSuccess(key)
	if !limiter.IsAllowed(key) {
		t.Fatalf("expected key to be allowed after success reset")
	}
}

func TestCORSOriginValidation(t *testing.T) {
	os.Setenv("ALLOWED_ORIGINS", "https://app.agrireg.com,https://dashboard.agrireg.com")

	if !isAllowedOrigin("https://app.agrireg.com") {
		t.Fatalf("expected https://app.agrireg.com to be allowed")
	}
	if !isAllowedOrigin("https://dashboard.agrireg.com") {
		t.Fatalf("expected https://dashboard.agrireg.com to be allowed")
	}
	if isAllowedOrigin("https://malicious-site.com") {
		t.Fatalf("expected https://malicious-site.com to be denied")
	}
	if !isAllowedOrigin("http://localhost:5173") {
		t.Fatalf("expected localhost:5173 to be allowed by default")
	}
}




