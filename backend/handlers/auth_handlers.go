package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"agrireg/backend/database"
	"agrireg/backend/models"
)

// User Registration Handler
func HandleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req models.UserRegisterRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate inputs
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.PhoneNumber = strings.TrimSpace(req.PhoneNumber)
	req.Role = strings.TrimSpace(req.Role)

	if req.Email == "" || req.PhoneNumber == "" || req.Password == "" || req.Role == "" {
		writeError(w, http.StatusBadRequest, "Email, phone number, password, and role are mandatory")
		return
	}

	if len(req.Password) < 6 {
		writeError(w, http.StatusBadRequest, "Password must be at least 6 characters long")
		return
	}

	// Check if role is valid
	validRoles := map[string]bool{"admin": true, "owner": true, "operator": true, "read_only": true}
	if !validRoles[req.Role] {
		writeError(w, http.StatusBadRequest, "Invalid role. Must be: admin, owner, operator, or read_only")
		return
	}

	db := database.DB

	// Check if self-registration is enabled in settings
	var selfRegVal string
	_ = db.QueryRow("SELECT value FROM import_metadata WHERE key = 'self_registration_enabled'").Scan(&selfRegVal)
	if selfRegVal != "true" {
		writeError(w, http.StatusForbidden, "Self-registration is currently disabled. Please contact an administrator.")
		return
	}

	// Check RBAC for registration:
	// Only admin can create other admins. Operators/read_only cannot create owners.
	// But let's allow public registration for 'owner' and 'read_only' roles initially,
	// so the database can be initialized with the first user (usually an owner or admin).
	// We can check if any user exists. If not, allow the first user to be created as 'admin' or 'owner'.
	var userCount int
	_ = db.QueryRow("SELECT COUNT(*) FROM users").Scan(&userCount)

	// Try to get authenticated user if token is present (since register route is public)
	var authUser AuthenticatedUser
	var isAuthed bool
	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		parts := strings.Split(authHeader, " ")
		if len(parts) == 2 && strings.ToLower(parts[0]) == "bearer" {
			claims, err := VerifyJWT(parts[1])
			if err == nil {
				authUser = AuthenticatedUser{
					UserID:  claims.UserID,
					Role:    claims.Role,
					FarmIDs: claims.FarmIDs,
				}
				isAuthed = true
			}
		}
	}

	if userCount > 0 {
		// If users exist, check if the current requester is authorized.
		// If they register as 'admin' or 'operator', they must be logged in as 'admin' or 'owner' respectively.
		if req.Role == "admin" {
			if !isAuthed || authUser.Role != "admin" {
				writeError(w, http.StatusForbidden, "Only admin users can register new admins")
				return
			}
		} else if req.Role == "operator" {
			if !isAuthed || (authUser.Role != "admin" && authUser.Role != "owner") {
				writeError(w, http.StatusForbidden, "Only admins or owners can register operators")
				return
			}
		}
	} else {
		// If it's the very first user, override and force role to 'admin' to avoid lockouts!
		if req.Role != "admin" {
			req.Role = "admin"
		}
	}

	// Hash password
	pwdHash, err := HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	// If it's the very first user, they must be verified automatically to allow bootstrap
	var emailEnabled bool
	if userCount > 0 {
		settings, err := GetSMTPSettings(db)
		if err == nil {
			emailEnabled = settings.Enabled
		}
	}

	tx, err := db.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to start database transaction")
		return
	}
	defer tx.Rollback()

	// Check if email already exists
	var exists bool
	err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)", req.Email).Scan(&exists)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if exists {
		writeError(w, http.StatusConflict, "A user with this email address already exists")
		return
	}

	// Create User
	var userID string
	var tokenStr string
	if emailEnabled {
		tokenStr, err = generateRandomToken()
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to generate token")
			return
		}
		expiresAt := time.Now().Add(24 * time.Hour)

		err = tx.QueryRow(`
			INSERT INTO users (email, phone_number, password_hash, role, is_verified, verification_token, verification_token_expires_at, is_approved) 
			VALUES ($1, $2, $3, $4, FALSE, $5, $6, FALSE) 
			RETURNING id
		`, req.Email, req.PhoneNumber, pwdHash, req.Role, tokenStr, expiresAt).Scan(&userID)
	} else {
		err = tx.QueryRow(`
			INSERT INTO users (email, phone_number, password_hash, role, is_verified, is_approved) 
			VALUES ($1, $2, $3, $4, TRUE, FALSE) 
			RETURNING id
		`, req.Email, req.PhoneNumber, pwdHash, req.Role).Scan(&userID)
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to create user: %v", err))
		return
	}

	// Link user to farms
	var farmIDs []string
	if len(req.FarmIDs) > 0 {
		stmt, err := tx.Prepare("INSERT INTO user_farms (user_id, farm_id) VALUES ($1, $2)")
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer stmt.Close()

		for _, fID := range req.FarmIDs {
			// Validate if farm exists
			var farmExists bool
			err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM farms WHERE id = $1)", fID).Scan(&farmExists)
			if err != nil || !farmExists {
				writeError(w, http.StatusBadRequest, fmt.Sprintf("Farm ID %s does not exist", fID))
				return
			}

			_, err = stmt.Exec(userID, fID)
			if err != nil {
				writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to map farm: %v", err))
				return
			}
			farmIDs = append(farmIDs, fID)
		}
	}

	if emailEnabled {
		err = SendVerificationEmail(db, req.Email, tokenStr)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to send verification email: "+err.Error())
			return
		}
	}

	err = tx.Commit()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to commit database transaction")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if emailEnabled {
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"verification_required": true,
			"email":                 req.Email,
		})
	} else {
		// Generate JWT
		token, err := GenerateJWT(userID, req.Role, farmIDs, false)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to generate JWT")
			return
		}

		_ = json.NewEncoder(w).Encode(models.UserAuthResponse{
			Token: token,
			User: models.User{
				ID:          userID,
				Email:       req.Email,
				PhoneNumber: req.PhoneNumber,
				Role:        req.Role,
			},
		})
	}
}

// User Login Handler
func HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	clientIP := getClientIP(r)

	var req models.UserLoginRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	rateLimitKey := fmt.Sprintf("%s:%s", clientIP, req.Email)

	if !defaultLoginLimiter.IsAllowed(rateLimitKey) {
		writeError(w, http.StatusTooManyRequests, "Too many failed login attempts. Please try again in 15 minutes.")
		return
	}

	db := database.DB

	// Lookup User
	var u models.User
	var passwordHash string
	var isVerified bool
	var isApproved bool
	err = db.QueryRow(`
		SELECT id, email, phone_number, password_hash, role, is_verified, must_change_password, is_approved 
		FROM users 
		WHERE email = $1
	`, req.Email).Scan(&u.ID, &u.Email, &u.PhoneNumber, &passwordHash, &u.Role, &isVerified, &u.MustChangePassword, &isApproved)
	
	if err != nil {
		if err == sql.ErrNoRows {
			defaultLoginLimiter.RecordFailure(rateLimitKey)
			writeError(w, http.StatusUnauthorized, "Invalid email or password")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Verify Password
	if !CheckPasswordHash(req.Password, passwordHash) {
		defaultLoginLimiter.RecordFailure(rateLimitKey)
		writeError(w, http.StatusUnauthorized, "Invalid email or password")
		return
	}

	// Successful credential check: reset failure counters
	defaultLoginLimiter.RecordSuccess(rateLimitKey)

	if !isApproved {
		writeError(w, http.StatusForbidden, "Your account is pending administrator approval")
		return
	}

	if !isVerified {
		writeError(w, http.StatusForbidden, "Please verify your email address before logging in")
		return
	}

	// Retrieve user's mapped farm IDs
	farmIDs := []string{}
	rows, err := db.Query("SELECT farm_id FROM user_farms WHERE user_id = $1", u.ID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var fID string
			if err := rows.Scan(&fID); err == nil {
				farmIDs = append(farmIDs, fID)
			}
		}
	}

	// Generate JWT
	token, err := GenerateJWT(u.ID, u.Role, farmIDs, u.MustChangePassword)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to generate JWT")
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(models.UserAuthResponse{
		Token: token,
		User:  u,
	})
}

// User Profile Handler (Me)
func HandleMe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	authUser, ok := GetUserFromContext(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	db := database.DB
	var u models.User
	err := db.QueryRow("SELECT id, email, phone_number, role, created_at, must_change_password, is_approved FROM users WHERE id = $1", authUser.UserID).
		Scan(&u.ID, &u.Email, &u.PhoneNumber, &u.Role, &u.CreatedAt, &u.MustChangePassword, &u.IsApproved)
	if err != nil {
		writeError(w, http.StatusNotFound, "User not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(u)
}

// HandleVerifyEmail handles GET /api/v1/auth/verify?token=...
func HandleVerifyEmail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	token := r.URL.Query().Get("token")
	if token == "" {
		writeError(w, http.StatusBadRequest, "Token is required")
		return
	}

	db := database.DB

	// Retrieve app base URL to redirect back to frontend
	settings, err := GetSMTPSettings(db)
	appURL := "http://localhost:8080"
	if err == nil && settings.AppURL != "" {
		appURL = settings.AppURL
	}

	var userID string
	var expiresAt time.Time
	err = db.QueryRow(`
		SELECT id, verification_token_expires_at 
		FROM users 
		WHERE verification_token = $1
	`, token).Scan(&userID, &expiresAt)

	if err != nil {
		if err == sql.ErrNoRows {
			// Token invalid, redirect with error
			http.Redirect(w, r, appURL+"/?email_verified=false", http.StatusFound)
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if time.Now().After(expiresAt) {
		// Token expired, redirect with error
		http.Redirect(w, r, appURL+"/?email_verified=false", http.StatusFound)
		return
	}

	// Token is valid, update user status
	_, err = db.Exec(`
		UPDATE users 
		SET is_verified = TRUE, verification_token = NULL, verification_token_expires_at = NULL 
		WHERE id = $1
	`, userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Success, redirect to frontend with success param
	http.Redirect(w, r, appURL+"/?email_verified=true", http.StatusFound)
}

func generateRandomToken() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

type PasswordChangeRequest struct {
	Password string `json:"password" binding:"required"`
}

// HandleChangePassword allows a restricted user to change their password and clear the constraint
func HandleChangePassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	authUser, ok := GetUserFromContext(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	if authUser.Role == "read_only" {
		writeError(w, http.StatusForbidden, "Users in read-only mode cannot change passwords")
		return
	}

	var req PasswordChangeRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	req.Password = strings.TrimSpace(req.Password)
	if req.Password == "" {
		writeError(w, http.StatusBadRequest, "Password is required")
		return
	}

	if len(req.Password) < 6 {
		writeError(w, http.StatusBadRequest, "Password must be at least 6 characters long")
		return
	}

	pwdHash, err := HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to hash password")
		return
	}

	db := database.DB
	_, err = db.Exec(`
		UPDATE users 
		SET password_hash = $1, must_change_password = FALSE 
		WHERE id = $2
	`, pwdHash, authUser.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update password: "+err.Error())
		return
	}

	// Generate a new JWT token without must_change_password flag
	token, err := GenerateJWT(authUser.UserID, authUser.Role, authUser.FarmIDs, false)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to generate new JWT token")
		return
	}

	// Fetch updated user details
	var u models.User
	err = db.QueryRow("SELECT id, email, phone_number, role, created_at, must_change_password, is_approved FROM users WHERE id = $1", authUser.UserID).
		Scan(&u.ID, &u.Email, &u.PhoneNumber, &u.Role, &u.CreatedAt, &u.MustChangePassword, &u.IsApproved)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to retrieve user: "+err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(models.UserAuthResponse{
		Token: token,
		User:  u,
	})
}

// HandleGetRegistrationStatus returns whether self-registration is enabled
func HandleGetRegistrationStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	db := database.DB
	enabled := false
	var val string
	err := db.QueryRow("SELECT value FROM import_metadata WHERE key = 'self_registration_enabled'").Scan(&val)
	if err == nil {
		enabled = val == "true"
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]bool{
		"enabled": enabled,
	})
}

// HandleSaveSelfRegistrationSettings lets admins enable/disable self-registration
func HandleSaveSelfRegistrationSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Validate requester is an admin
	authUser, ok := GetUserFromContext(r)
	if !ok || authUser.Role != "admin" {
		writeError(w, http.StatusForbidden, "Forbidden: Only admins can manage self-registration settings")
		return
	}

	type SaveSelfRegistrationReq struct {
		Enabled bool `json:"enabled"`
	}

	var req SaveSelfRegistrationReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	db := database.DB
	valStr := "false"
	if req.Enabled {
		valStr = "true"
	}

	_, err := db.Exec(`
		INSERT INTO import_metadata (key, value, updated_at)
		VALUES ('self_registration_enabled', $1, NOW())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()
	`, valStr)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to save settings: "+err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"success"}`))
}
