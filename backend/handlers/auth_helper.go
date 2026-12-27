package handlers

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"agrireg/backend/database"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	jwtKey   []byte
	jwtKeyMu sync.RWMutex
)

func init() {
	InitJWTKey()
}

// InitJWTKey initializes and validates the JWT signing key.
// In production (APP_ENV=production), it strictly requires a JWT_SECRET of at least 32 characters.
// In development/test mode, if JWT_SECRET is unset, it generates a cryptographically secure random key
// for the process session rather than falling back to a static, publicly known secret.
func InitJWTKey() {
	jwtKeyMu.Lock()
	defer jwtKeyMu.Unlock()

	secret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	appEnv := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))

	if secret == "" {
		if appEnv == "production" {
			log.Fatal("FATAL SECURITY CONFIGURATION: The JWT_SECRET environment variable is mandatory in production and must be at least 32 characters.")
		}
		// In development or test, generate a secure random 32-byte key for the session
		randomKey := make([]byte, 32)
		if _, err := rand.Read(randomKey); err != nil {
			log.Fatalf("FATAL: Failed to generate secure random key for JWT: %v", err)
		}
		jwtKey = randomKey
		log.Println("SECURITY WARNING: JWT_SECRET environment variable is not set. A temporary random 256-bit key was generated for this session.")
		return
	}

	if len(secret) < 32 {
		if appEnv == "production" {
			log.Fatal("FATAL SECURITY CONFIGURATION: JWT_SECRET must be at least 32 characters long for secure HMAC-SHA256 in production.")
		}
		log.Println("SECURITY NOTICE: JWT_SECRET is shorter than 32 characters. A 256-bit key (32+ characters) is recommended.")
	}

	jwtKey = []byte(secret)
}

func getJWTKey() []byte {
	jwtKeyMu.RLock()
	defer jwtKeyMu.RUnlock()
	return jwtKey
}

// SetJWTKeyForTest allows unit tests to set an explicit test key
func SetJWTKeyForTest(key []byte) {
	jwtKeyMu.Lock()
	defer jwtKeyMu.Unlock()
	jwtKey = key
}

type Claims struct {
	UserID             string   `json:"user_id"`
	Role               string   `json:"role"`
	FarmIDs            []string `json:"farm_ids"`
	MustChangePassword bool     `json:"must_change_password"`
	jwt.RegisteredClaims
}

type contextKey string
const UserContextKey contextKey = "user"

type AuthenticatedUser struct {
	UserID             string
	Role               string
	FarmIDs            []string
	MustChangePassword bool
}

// Helper to get environment variable with fallback (declared locally to avoid duplicate imports conflict)
func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

// GenerateJWT creates a new JWT token for a user
func GenerateJWT(userID string, role string, farmIDs []string, mustChangePassword bool) (string, error) {
	expirationTime := time.Now().Add(24 * time.Hour) // Token valid for 24h
	claims := &Claims{
		UserID:             userID,
		Role:               role,
		FarmIDs:            farmIDs,
		MustChangePassword: mustChangePassword,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(getJWTKey())
}

// VerifyJWT parses and validates a token
func VerifyJWT(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return getJWTKey(), nil
	})
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("invalid token")
	}
	return claims, nil
}

// HashPassword hashes a plain text password using bcrypt
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPasswordHash compares plain text password with hashed password
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// AuthMiddleware wraps standard HTTP handlers to require a valid JWT token
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			writeError(w, http.StatusUnauthorized, "Missing Authorization header")
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			writeError(w, http.StatusUnauthorized, "Invalid Authorization header format. Use: Bearer <token>")
			return
		}

		tokenStr := parts[1]
		claims, err := VerifyJWT(tokenStr)
		if err != nil {
			writeError(w, http.StatusUnauthorized, fmt.Sprintf("Invalid or expired token: %v", err))
			return
		}

		if database.DB != nil {
			var isApproved bool
			if err := database.DB.QueryRow("SELECT is_approved FROM users WHERE id = $1", claims.UserID).Scan(&isApproved); err != nil || !isApproved {
				writeError(w, http.StatusForbidden, "Your account is pending administrator approval")
				return
			}
		}

		// Inject user info into Context
		authUser := AuthenticatedUser{
			UserID:             claims.UserID,
			Role:               claims.Role,
			FarmIDs:            claims.FarmIDs,
			MustChangePassword: claims.MustChangePassword,
		}

		// Restrict access if password change is required
		if authUser.MustChangePassword && r.URL.Path != "/api/v1/auth/change-password" && r.URL.Path != "/api/v1/auth/me" {
			writeError(w, http.StatusForbidden, "password_change_required")
			return
		}

		ctx := context.WithValue(r.Context(), UserContextKey, authUser)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// GetUserFromContext extracts authenticated user details from the request context
func GetUserFromContext(r *http.Request) (AuthenticatedUser, bool) {
	val := r.Context().Value(UserContextKey)
	if val == nil {
		return AuthenticatedUser{}, false
	}
	user, ok := val.(AuthenticatedUser)
	return user, ok
}

// CheckRoleAndFarm checks if user has one of the allowed roles and is associated with the farm (if needed)
func CheckRoleAndFarm(user AuthenticatedUser, allowedRoles []string, requestedFarmID string) bool {
	// 1. Check Role
	roleOk := false
	for _, role := range allowedRoles {
		if user.Role == role {
			roleOk = true
			break
		}
	}
	if !roleOk {
		return false
	}

	// 2. Only admins can bypass farm checks
	if user.Role == "admin" {
		return true
	}

	// 3. For other roles, if a farm_id is requested, user must be associated with it
	if requestedFarmID != "" {
		for _, fID := range user.FarmIDs {
			if fID == requestedFarmID {
				return true
			}
		}
		return false
	}

	return true
}

// LicenseCheckMiddleware wraps HTTP handlers to require a valid Lemon Squeezy license
func LicenseCheckMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		valid, _, _, _ := IsLicenseValid()
		if !valid {
			writeError(w, http.StatusPaymentRequired, "subscription_required")
			return
		}
		next.ServeHTTP(w, r)
	}
}
