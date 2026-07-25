package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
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
	FarmIDs     []string `json:"farm_ids"`
}

type UserResponse struct {
	ID          string   `json:"id"`
	Email       string   `json:"email"`
	PhoneNumber string   `json:"phone_number"`
	Role        string   `json:"role"`
	CreatedAt   time.Time `json:"created_at"`
	FarmIDs     []string `json:"farm_ids"`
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
			// Admin gets all users
			rows, err = db.Query("SELECT id, email, phone_number, role, created_at FROM users ORDER BY email ASC")
		} else {
			// Owner gets only operator and read_only users
			rows, err = db.Query("SELECT id, email, phone_number, role, created_at FROM users WHERE role IN ('operator', 'read_only') ORDER BY email ASC")
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		for rows.Next() {
			var u UserResponse
			if err := rows.Scan(&u.ID, &u.Email, &u.PhoneNumber, &u.Role, &u.CreatedAt); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}

			// Query farm associations for this user
			farmRows, err := db.Query("SELECT farm_id FROM user_farms WHERE user_id = $1", u.ID)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			u.FarmIDs = []string{}
			for farmRows.Next() {
				var fID string
				if err := farmRows.Scan(&fID); err == nil {
					// Owner only sees associations with their managed farms
					if authUser.Role == "admin" || managedFarms[fID] {
						u.FarmIDs = append(u.FarmIDs, fID)
					}
				}
			}
			farmRows.Close()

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

			// Insert new user
			err = tx.QueryRow(`
				INSERT INTO users (email, phone_number, password_hash, role) 
				VALUES ($1, $2, $3, $4) RETURNING id
			`, req.Email, req.PhoneNumber, pwdHash, req.Role).Scan(&targetUserID)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
		} else {
			// Check if owner is trying to manage an admin/owner
			if authUser.Role == "owner" && (existingRole == "admin" || existingRole == "owner") {
				writeError(w, http.StatusForbidden, "Owners cannot modify admin or owner accounts")
				return
			}

			// Update existing user details (only update password if provided)
			if req.Password != "" {
				pwdHash, err := HashPassword(req.Password)
				if err != nil {
					writeError(w, http.StatusInternalServerError, "Failed to hash password")
					return
				}
				_, err = tx.Exec(`
					UPDATE users SET phone_number = $1, password_hash = $2, role = $3 WHERE id = $4
				`, req.PhoneNumber, pwdHash, req.Role, targetUserID)
			} else {
				_, err = tx.Exec(`
					UPDATE users SET phone_number = $1, role = $2 WHERE id = $3
				`, req.PhoneNumber, req.Role, targetUserID)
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
		rows.Close()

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
