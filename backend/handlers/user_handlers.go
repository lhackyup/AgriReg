package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"agrireg/backend/database"
)

type UserManageRequest struct {
	ID          string   `json:"id"`
	Email       string   `json:"email"`
	PhoneNumber string   `json:"phone_number"`
	Password    string   `json:"password,omitempty"`
	Role        string   `json:"role"`
	IsApproved  bool     `json:"is_approved"`
	FarmIDs     []string `json:"farm_ids"`
}

type UserResponse struct {
	ID                 string    `json:"id"`
	Email              string    `json:"email"`
	PhoneNumber        string    `json:"phone_number"`
	Role               string    `json:"role"`
	CreatedAt          time.Time `json:"created_at"`
	IsVerified         bool      `json:"is_verified"`
	IsApproved         bool      `json:"is_approved"`
	FarmIDs            []string  `json:"farm_ids"`
}

// HandleUsers handles GET and POST requests for user management.
func HandleUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	authUser, ok := GetUserFromContext(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	if authUser.Role != "admin" && authUser.Role != "owner" {
		writeError(w, http.StatusForbidden, "Forbidden: Only admins and owners can access user management")
		return
	}

	db := database.DB

	// Retrieve farms managed by the current authenticated user
	managedFarms := make(map[string]bool)
	if authUser.Role == "owner" {
		rows, err := db.Query("SELECT farm_id FROM user_farms WHERE user_id = $1", authUser.UserID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()
		for rows.Next() {
			var fID string
			if err := rows.Scan(&fID); err == nil {
				managedFarms[fID] = true
			}
		}
	} else if authUser.Role == "admin" {
		rows, err := db.Query("SELECT id FROM farms")
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()
		for rows.Next() {
			var fID string
			if err := rows.Scan(&fID); err == nil {
				managedFarms[fID] = true
			}
		}
	}

	if r.Method == http.MethodGet {
		// --- GET /api/v1/users ---
		var users []UserResponse
		var rows *sql.Rows
		var err error

		if authUser.Role == "admin" {
			// Admin gets all users with aggregated farm IDs (avoids N+1 queries)
			rows, err = db.Query(`
				SELECT u.id, u.email, u.phone_number, u.role, u.created_at, u.is_verified, u.is_approved,
				       COALESCE(string_agg(DISTINCT uf.farm_id::text, ','), '')
				FROM users u
				LEFT JOIN user_farms uf ON u.id = uf.user_id
				GROUP BY u.id, u.email, u.phone_number, u.role, u.created_at, u.is_verified, u.is_approved
				ORDER BY u.email ASC
			`)
		} else {
			// Owner gets only operator and read_only users associated with their managed farms
			rows, err = db.Query(`
				SELECT u.id, u.email, u.phone_number, u.role, u.created_at, u.is_verified, u.is_approved,
				       COALESCE(string_agg(DISTINCT uf2.farm_id::text, ','), '')
				FROM users u
				JOIN user_farms uf ON u.id = uf.user_id
				LEFT JOIN user_farms uf2 ON u.id = uf2.user_id
				WHERE u.role IN ('operator', 'read_only')
				  AND uf.farm_id IN (SELECT farm_id FROM user_farms WHERE user_id = $1)
				GROUP BY u.id, u.email, u.phone_number, u.role, u.created_at, u.is_verified, u.is_approved
				ORDER BY u.email ASC
			`, authUser.UserID)
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		for rows.Next() {
			var u UserResponse
			var farmIDsCSV string
			if err := rows.Scan(&u.ID, &u.Email, &u.PhoneNumber, &u.Role, &u.CreatedAt, &u.IsVerified, &u.IsApproved, &farmIDsCSV); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}

			u.FarmIDs = []string{}
			if farmIDsCSV != "" {
				for _, fID := range strings.Split(farmIDsCSV, ",") {
					if fID != "" && (authUser.Role == "admin" || managedFarms[fID]) {
						u.FarmIDs = append(u.FarmIDs, fID)
					}
				}
			}

			users = append(users, u)
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(users)
		return

	} else if r.Method == http.MethodPost {
		// --- POST /api/v1/users ---
		var req UserManageRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request payload")
			return
		}

		req.Email = strings.TrimSpace(strings.ToLower(req.Email))
		if req.Email == "" || req.PhoneNumber == "" || req.Role == "" {
			writeError(w, http.StatusBadRequest, "Email, phone number, and role are required fields")
			return
		}

		// Role validation
		validRoles := map[string]bool{"admin": true, "owner": true, "operator": true, "read_only": true}
		if !validRoles[req.Role] {
			writeError(w, http.StatusBadRequest, "Invalid role")
			return
		}

		// Owner permissions restriction
		if authUser.Role == "owner" {
			if req.Role == "admin" || req.Role == "owner" {
				writeError(w, http.StatusForbidden, "Owners cannot manage admin or owner roles")
				return
			}
		}

		// Validate that all requested farm IDs are managed by the current user
		for _, fID := range req.FarmIDs {
			if !managedFarms[fID] {
				writeError(w, http.StatusForbidden, "Forbidden: You do not manage farm "+fID)
				return
			}
		}

		tx, err := db.Begin()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer tx.Rollback()

		var targetUserID string
		var existingRole string
		var isNew bool

		// Check if user already exists
		err = tx.QueryRow("SELECT id, role FROM users WHERE email = $1", req.Email).Scan(&targetUserID, &existingRole)
		if err == sql.ErrNoRows {
			isNew = true
		} else if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		if isNew {
			if req.Password == "" {
				writeError(w, http.StatusBadRequest, "Password is required for new users")
				return
			}

			pwdHash, err := HashPassword(req.Password)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "Failed to hash password")
				return
			}

			// Check SMTP settings to see if email verification is enabled
			settings, err := GetSMTPSettings(db)
			var emailEnabled bool
			if err == nil {
				emailEnabled = settings.Enabled
			}

			var tokenStr string
			if emailEnabled {
				tokenStr, err = generateRandomToken()
				if err != nil {
					writeError(w, http.StatusInternalServerError, "Failed to generate token: "+err.Error())
					return
				}
				expiresAt := time.Now().Add(24 * time.Hour)

				err = tx.QueryRow(`
					INSERT INTO users (email, phone_number, password_hash, role, is_verified, verification_token, verification_token_expires_at, is_approved) 
					VALUES ($1, $2, $3, $4, FALSE, $5, $6, $7) RETURNING id
				`, req.Email, req.PhoneNumber, pwdHash, req.Role, tokenStr, expiresAt, req.IsApproved).Scan(&targetUserID)
			} else {
				err = tx.QueryRow(`
					INSERT INTO users (email, phone_number, password_hash, role, is_verified, is_approved) 
					VALUES ($1, $2, $3, $4, TRUE, $5) RETURNING id
				`, req.Email, req.PhoneNumber, pwdHash, req.Role, req.IsApproved).Scan(&targetUserID)
			}
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}

			if emailEnabled {
				err = SendVerificationEmail(db, req.Email, tokenStr)
				if err != nil {
					writeError(w, http.StatusInternalServerError, "Failed to send verification email: "+err.Error())
					return
				}
			}
		} else {
			// Check if owner is trying to manage an admin/owner
			if authUser.Role == "owner" {
				if existingRole == "admin" || existingRole == "owner" {
					writeError(w, http.StatusForbidden, "Owners cannot modify admin or owner accounts")
					return
				}

				// BOLA validation: check that the target user is currently associated with at least one farm managed by this owner
				var hasCommonFarm bool
				err = tx.QueryRow(`
					SELECT EXISTS (
						SELECT 1 FROM user_farms uf1
						JOIN user_farms uf2 ON uf1.farm_id = uf2.farm_id
						WHERE uf1.user_id = $1 AND uf2.user_id = $2
					)
				`, authUser.UserID, targetUserID).Scan(&hasCommonFarm)
				if err != nil {
					writeError(w, http.StatusInternalServerError, err.Error())
					return
				}

				if !hasCommonFarm {
					writeError(w, http.StatusForbidden, "Forbidden: You cannot modify an account that is not associated with any of your managed farms")
					return
				}
			}

			// Update existing user details (only update password if provided)
			if req.Password != "" {
				pwdHash, err := HashPassword(req.Password)
				if err != nil {
					writeError(w, http.StatusInternalServerError, "Failed to hash password")
					return
				}
				_, err = tx.Exec(`
					UPDATE users SET phone_number = $1, password_hash = $2, role = $3, is_approved = $4 WHERE id = $5
				`, req.PhoneNumber, pwdHash, req.Role, req.IsApproved, targetUserID)
			} else {
				_, err = tx.Exec(`
					UPDATE users SET phone_number = $1, role = $2, is_approved = $3 WHERE id = $4
				`, req.PhoneNumber, req.Role, req.IsApproved, targetUserID)
			}
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}

		// Update Farm Associations inside userManagedFarms scope
		// 1. Fetch current associations
		rows, err := tx.Query("SELECT farm_id FROM user_farms WHERE user_id = $1", targetUserID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		existingFarms := make(map[string]bool)
		for rows.Next() {
			var fID string
			if err := rows.Scan(&fID); err == nil {
				existingFarms[fID] = true
			}
		}
		_ = rows.Close()

		// 2. Add new associations
		desiredFarms := make(map[string]bool)
		for _, fID := range req.FarmIDs {
			desiredFarms[fID] = true
			if !existingFarms[fID] {
				_, err = tx.Exec("INSERT INTO user_farms (user_id, farm_id) VALUES ($1, $2)", targetUserID, fID)
				if err != nil {
					writeError(w, http.StatusInternalServerError, err.Error())
					return
				}
			}
		}

		// 3. Remove deselected associations (only within the managed farms scope of the requester)
		for fID := range existingFarms {
			if managedFarms[fID] && !desiredFarms[fID] {
				_, err = tx.Exec("DELETE FROM user_farms WHERE user_id = $1 AND farm_id = $2", targetUserID, fID)
				if err != nil {
					writeError(w, http.StatusInternalServerError, err.Error())
					return
				}
			}
		}

		if err := tx.Commit(); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"success"}`))
		return
	}

	writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
}

// HandleDissociateUser handles DELETE /api/v1/users/{id}/farms/{farm_id}.
func HandleDissociateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	authUser, ok := GetUserFromContext(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	if authUser.Role != "admin" && authUser.Role != "owner" {
		writeError(w, http.StatusForbidden, "Forbidden: Only admins and owners can dissociate users")
		return
	}

	// Parse URL path to extract userID and farmID
	// The path format will be /api/v1/users/{id}/farms/{farm_id}
	path := r.URL.Path
	parts := strings.Split(path, "/")
	if len(parts) < 7 || parts[3] != "users" || parts[5] != "farms" {
		writeError(w, http.StatusBadRequest, "Invalid URI format")
		return
	}

	userID := parts[4]
	farmID := parts[6]

	db := database.DB

	// Check permissions on this specific farm
	if authUser.Role == "owner" {
		var exists bool
		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM user_farms WHERE user_id = $1 AND farm_id = $2)", authUser.UserID, farmID).Scan(&exists)
		if err != nil || !exists {
			writeError(w, http.StatusForbidden, "Forbidden: You do not manage this farm")
			return
		}

		// Prevent owners from dissociating admin/owner accounts
		var targetRole string
		err = db.QueryRow("SELECT role FROM users WHERE id = $1", userID).Scan(&targetRole)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if targetRole == "admin" || targetRole == "owner" {
			writeError(w, http.StatusForbidden, "Owners cannot manage admin or owner accounts")
			return
		}
	}

	_, err := db.Exec("DELETE FROM user_farms WHERE user_id = $1 AND farm_id = $2", userID, farmID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"success"}`))
}

// HandleDeleteUser handles DELETE /api/v1/users/{id}.
func HandleDeleteUser(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	authUser, ok := GetUserFromContext(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Only admin can delete users
	if authUser.Role != "admin" {
		writeError(w, http.StatusForbidden, "Forbidden: Only admins can delete users")
		return
	}

	// Parse URL path to extract userID
	path := r.URL.Path
	parts := strings.Split(path, "/")
	if len(parts) < 5 || parts[3] != "users" {
		writeError(w, http.StatusBadRequest, "Invalid URI format")
		return
	}

	userID := parts[4]

	// Admin cannot delete themselves
	if userID == authUser.UserID {
		writeError(w, http.StatusBadRequest, "Forbidden: Administrators cannot delete their own account")
		return
	}

	db := database.DB

	_, err := db.Exec("DELETE FROM users WHERE id = $1", userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"success"}`))
}

// HandleGetEmailSettings returns SMTP configurations (except for the password which is masked)
func HandleGetEmailSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Validate requester is an admin
	authUser, ok := GetUserFromContext(r)
	if !ok || authUser.Role != "admin" {
		writeError(w, http.StatusForbidden, "Forbidden: Only admins can read email settings")
		return
	}

	db := database.DB
	settings, err := GetSMTPSettings(db)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Mask password
	passwordPlaceholder := ""
	if settings.Password != "" {
		passwordPlaceholder = "********"
	}

	response := map[string]interface{}{
		"enabled":       settings.Enabled,
		"smtp_host":     settings.Host,
		"smtp_port":     settings.Port,
		"smtp_user":     settings.User,
		"smtp_password": passwordPlaceholder,
		"smtp_from":     settings.From,
		"smtp_security": settings.Security,
		"app_url_base":  settings.AppURL,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}

// HandleSaveEmailSettings saves the SMTP settings to import_metadata after testing SMTP connection
func HandleSaveEmailSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Validate requester is an admin
	authUser, ok := GetUserFromContext(r)
	if !ok || authUser.Role != "admin" {
		writeError(w, http.StatusForbidden, "Forbidden: Only admins can write email settings")
		return
	}

	type SaveEmailSettingsReq struct {
		Enabled  bool   `json:"enabled"`
		Host     string `json:"smtp_host"`
		Port     int    `json:"smtp_port"`
		User     string `json:"smtp_user"`
		Password string `json:"smtp_password"`
		From     string `json:"smtp_from"`
		Security string `json:"smtp_security"` // ssl, tls, none
		AppURL   string `json:"app_url_base"`
	}

	var req SaveEmailSettingsReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	db := database.DB

	// If enabled, we MUST test the connection
	if req.Enabled {
		if req.Host == "" || req.Port <= 0 || req.From == "" {
			writeError(w, http.StatusBadRequest, "Host, port, and sender address are required when verification is enabled")
			return
		}

		// Handle masked password placeholder
		actualPassword := req.Password
		if actualPassword == "********" {
			// Read current password from db
			currentSettings, err := GetSMTPSettings(db)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "Failed to load current SMTP settings: "+err.Error())
				return
			}
			actualPassword = currentSettings.Password
		}

		testSettings := SMTPSettings{
			Enabled:  true,
			Host:     req.Host,
			Port:     req.Port,
			User:     req.User,
			Password: actualPassword,
			From:     req.From,
			Security: req.Security,
		}

		// Send test email to sender to verify SMTP configuration
		testSubject := "AgriReg SMTP Test Email"
		testBody := "This is a test email to confirm your SMTP configuration on AgriReg is working successfully!"
		err := DialAndSend(testSettings, req.From, testSubject, testBody)
		if err != nil {
			writeError(w, http.StatusBadRequest, "SMTP Test failed: "+err.Error())
			return
		}
	}

	// Begin Transaction to save settings
	tx, err := db.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer tx.Rollback()

	upsertSetting := func(key, val string) error {
		_, err := tx.Exec(`
			INSERT INTO import_metadata (key, value, updated_at)
			VALUES ($1, $2, NOW())
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()
		`, key, val)
		return err
	}

	enabledStr := "false"
	if req.Enabled {
		enabledStr = "true"
	}

	if err := upsertSetting("email_verification_enabled", enabledStr); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := upsertSetting("smtp_host", req.Host); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := upsertSetting("smtp_port", strconv.Itoa(req.Port)); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := upsertSetting("smtp_user", req.User); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if req.Password != "********" {
		encryptedPass, encErr := EncryptSecret(req.Password)
		if encErr != nil {
			writeError(w, http.StatusInternalServerError, "Failed to encrypt smtp_password: "+encErr.Error())
			return
		}
		if err := upsertSetting("smtp_password", encryptedPass); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}
	if err := upsertSetting("smtp_from", req.From); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := upsertSetting("smtp_security", req.Security); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := upsertSetting("app_url_base", req.AppURL); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"success"}`))
}
