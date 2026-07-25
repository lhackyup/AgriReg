package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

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
	err = tx.QueryRow(`
		INSERT INTO users (email, phone_number, password_hash, role) 
		VALUES ($1, $2, $3, $4) 
		RETURNING id
	`, req.Email, req.PhoneNumber, pwdHash, req.Role).Scan(&userID)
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
	} else {
		// If no farm is specified, try to associate the user to the sample farm AgriSample (VAT: IT00000000000)
		var sampleFarmID string
		err = tx.QueryRow("SELECT id FROM farms WHERE vat_number = 'IT00000000000'").Scan(&sampleFarmID)
		if err == nil {
			_, err = tx.Exec("INSERT INTO user_farms (user_id, farm_id) VALUES ($1, $2)", userID, sampleFarmID)
			if err == nil {
				farmIDs = append(farmIDs, sampleFarmID)
			}
		}
	}

	err = tx.Commit()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to commit database transaction")
		return
	}

	// Generate JWT
	token, err := GenerateJWT(userID, req.Role, farmIDs)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to generate JWT")
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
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

// User Login Handler
func HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req models.UserLoginRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	db := database.DB

	// Lookup User
	var u models.User
	var passwordHash string
	err = db.QueryRow(`
		SELECT id, email, phone_number, password_hash, role 
		FROM users 
		WHERE email = $1
	`, req.Email).Scan(&u.ID, &u.Email, &u.PhoneNumber, &passwordHash, &u.Role)
	
	if err != nil {
		if err == sql.ErrNoRows {
			writeError(w, http.StatusUnauthorized, "Invalid email or password")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Verify Password
	if !CheckPasswordHash(req.Password, passwordHash) {
		writeError(w, http.StatusUnauthorized, "Invalid email or password")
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
	token, err := GenerateJWT(u.ID, u.Role, farmIDs)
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
	err := db.QueryRow("SELECT id, email, phone_number, role, created_at FROM users WHERE id = $1", authUser.UserID).
		Scan(&u.ID, &u.Email, &u.PhoneNumber, &u.Role, &u.CreatedAt)
	if err != nil {
		writeError(w, http.StatusNotFound, "User not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(u)
}
