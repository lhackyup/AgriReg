package handlers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"agrireg/backend/database"
	"agrireg/backend/models"
)

// Lemon Squeezy API Structures
type LemonSqueezyVerifyResponse struct {
	Activated  bool   `json:"activated"`
	Error      string `json:"error"`
	LicenseKey struct {
		ID              int    `json:"id"`
		Status          string `json:"status"` // "active", "inactive", "expired", "disabled"
		Key             string `json:"key"`
		ActivationLimit int    `json:"activation_limit"`
		ActivationUsage int    `json:"activation_usage"`
		ExpiresAt       string `json:"expires_at"`
	} `json:"license_key"`
}

// Helper to save license metadata
func saveLicenseMeta(key string, status string) error {
	db := database.DB
	
	// Update or insert license key
	_, err := db.Exec(`
		INSERT INTO import_metadata (key, value, updated_at) 
		VALUES ('license_key', $1, NOW()) 
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()
	`, key)
	if err != nil {
		return err
	}

	// Update or insert license status
	_, err = db.Exec(`
		INSERT INTO import_metadata (key, value, updated_at) 
		VALUES ('license_status', $1, NOW()) 
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()
	`, status)
	return err
}

// Helper to fetch license metadata from DB
func getLicenseMeta() (string, string, time.Time, error) {
	db := database.DB
	var key, status string
	var updatedAt time.Time

	// Read key
	err := db.QueryRow("SELECT value FROM import_metadata WHERE key = 'license_key'").Scan(&key)
	if err != nil {
		return "", "", time.Time{}, err
	}

	// Read status and updated_at
	err = db.QueryRow("SELECT value, updated_at FROM import_metadata WHERE key = 'license_status'").Scan(&status, &updatedAt)
	if err != nil {
		return key, "", time.Time{}, err
	}

	return key, status, updatedAt, nil
}

// Calls Lemon Squeezy API to validate/activate license key
func verifyLicenseWithLemonSqueezy(licenseKey string) (bool, string, error) {
	apiURL := "https://api.lemonsqueezy.com/v1/licenses/activate"
	
	requestBody, err := json.Marshal(map[string]string{
		"license_key":   licenseKey,
		"instance_name": "AgriReg-SelfHosted",
	})
	if err != nil {
		return false, "", err
	}

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(requestBody))
	if err != nil {
		return false, "", err
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return false, "", err // Network error
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusBadRequest {
		return false, "", fmt.Errorf("lemon squeezy api returned status %d", resp.StatusCode)
	}

	var verifyResp LemonSqueezyVerifyResponse
	if err := json.NewDecoder(resp.Body).Decode(&verifyResp); err != nil {
		return false, "", err
	}

	// If Lemon Squeezy says activated or status is active, license is valid
	if verifyResp.Activated && verifyResp.LicenseKey.Status == "active" {
		return true, "active", nil
	}

	status := verifyResp.LicenseKey.Status
	if status == "" {
		status = "inactive"
	}
	if verifyResp.Error != "" {
		log.Printf("Lemon Squeezy activation warning: %s", verifyResp.Error)
	}

	return false, status, nil
}

// Helper to get or initialize installation date
func getOrSetInstallationDate() (time.Time, error) {
	db := database.DB
	var val string
	err := db.QueryRow("SELECT value FROM import_metadata WHERE key = 'installation_date'").Scan(&val)
	if err != nil {
		if err == sql.ErrNoRows {
			// First start, save current time
			nowStr := time.Now().Format(time.RFC3339)
			_, err = db.Exec(`
				INSERT INTO import_metadata (key, value, updated_at) 
				VALUES ('installation_date', $1, NOW())
				ON CONFLICT (key) DO NOTHING
			`, nowStr)
			if err != nil {
				return time.Time{}, err
			}
			return time.Now(), nil
		}
		return time.Time{}, err
	}

	return time.Parse(time.RFC3339, val)
}

// BypassLicenseCheck controls whether Lemon Squeezy license verification is bypassed.
// Set to true to disable license verification for the project launch.
// Change to false to enable standard license verification.
const BypassLicenseCheck = true

// IsLicenseValid determines if the currently stored license is valid, handling dev bypass and grace periods
func IsLicenseValid() (bool, string, time.Time, error) {
	// For the initial project launch, license validation can be disabled globally by setting BypassLicenseCheck to true.
	if BypassLicenseCheck {
		return true, "active", time.Now(), nil
	}

	// Ensure installation date is set and read it
	instDate, err := getOrSetInstallationDate()
	if err != nil {
		log.Printf("Warning: failed to read/write installation date: %v", err)
		instDate = time.Now() // Fallback
	}

	// Read LICENSE_KEY from environment variables as priority
	envKey := os.Getenv("LICENSE_KEY")
	if envKey == "" {
		envKey = os.Getenv("license_key")
	}
	envKey = strings.TrimSpace(envKey)

	key, status, lastChecked, err := getLicenseMeta()
	key = strings.TrimSpace(key)

	// If environment license key is specified and differs from DB, override and save it
	if envKey != "" && envKey != key {
		key = envKey
		status = "inactive"
		_ = saveLicenseMeta(key, "inactive")
	}

	// 1. Check for Development Bypass
	appEnv := os.Getenv("APP_ENV")
	if appEnv == "" {
		appEnv = os.Getenv("app_env")
	}
	if appEnv == "" {
		appEnv = os.Getenv("APP_DEV")
	}
	if appEnv == "" {
		appEnv = os.Getenv("app_dev")
	}
	devBypassKey := strings.TrimSpace(os.Getenv("DEV_LICENSE_BYPASS_KEY"))
	if strings.ToLower(appEnv) == "development" && devBypassKey != "" && key == devBypassKey {
		if status != "active" {
			_ = saveLicenseMeta(key, "active")
		}
		return true, "active", time.Now(), nil
	}

	if key == "" {
		// No license key entered yet: check if within 14-day trial
		trialDuration := 14 * 24 * time.Hour
		if time.Since(instDate) < trialDuration {
			return true, "trial", instDate, nil
		}
		return false, "trial_expired", instDate, nil
	}

	// 2. Check if cache is still valid (less than 24 hours old)
	cacheDuration := 24 * time.Hour
	if status == "active" && time.Since(lastChecked) < cacheDuration {
		return true, "active", lastChecked, nil
	}

	// 3. Re-verify online since cache has expired (or it was marked inactive/expired)
	valid, newStatus, err := verifyLicenseWithLemonSqueezy(key)
	if err != nil {
		// Network error occurred! Apply Grace Period (allow offline access if previously active and checked within 7 days)
		graceDuration := 7 * 24 * time.Hour
		if status == "active" && time.Since(lastChecked) < graceDuration {
			log.Printf("Warning: Lemon Squeezy unreachable. Using cached active license (Grace Period). Error: %v", err)
			return true, "active", lastChecked, nil
		}
		// If outside grace period or not previously active, fail validation but keep old state
		return false, status, lastChecked, fmt.Errorf("network error during license validation and outside grace period: %w", err)
	}

	// Save new state
	if err := saveLicenseMeta(key, newStatus); err != nil {
		log.Printf("Warning: failed to save license meta: %v", err)
	}

	return valid, newStatus, time.Now(), nil
}

// POST /api/v1/license/activate
func HandleLicenseActivate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	authUser, ok := GetUserFromContext(r)
	if !ok || authUser.Role != "admin" {
		writeError(w, http.StatusForbidden, "Forbidden: Only administrators can activate licenses")
		return
	}

	var req models.LicenseActivateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	key := strings.TrimSpace(req.LicenseKey)
	if key == "" {
		writeError(w, http.StatusBadRequest, "License key is required")
		return
	}

	// 1. Dev Bypass Check
	appEnv := os.Getenv("APP_ENV")
	if appEnv == "" {
		appEnv = os.Getenv("app_env")
	}
	if appEnv == "" {
		appEnv = os.Getenv("APP_DEV")
	}
	if appEnv == "" {
		appEnv = os.Getenv("app_dev")
	}

	var valid bool
	var status string
	var err error

	devBypassKey := strings.TrimSpace(os.Getenv("DEV_LICENSE_BYPASS_KEY"))
	if strings.ToLower(appEnv) == "development" && devBypassKey != "" && key == devBypassKey {
		valid = true
		status = "active"
		log.Println("License activated via local development bypass key")
	} else {
		// 2. Real API validation
		valid, status, err = verifyLicenseWithLemonSqueezy(key)
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, fmt.Sprintf("Failed to contact Lemon Squeezy API: %v", err))
			return
		}
	}

	// Save key and status in database
	if err := saveLicenseMeta(key, status); err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to save license metadata: %v", err))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if !valid {
		w.WriteHeader(http.StatusPaymentRequired)
	} else {
		w.WriteHeader(http.StatusOK)
	}

	_ = json.NewEncoder(w).Encode(models.LicenseStatusResponse{
		Valid:       valid,
		LicenseKey:  key,
		Status:      status,
		LastChecked: time.Now(),
	})
}

// GET /api/v1/license/status
func HandleLicenseStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	valid, status, lastChecked, _ := IsLicenseValid()
	key, _, _, _ := getLicenseMeta()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(models.LicenseStatusResponse{
		Valid:       valid,
		LicenseKey:  key,
		Status:      status,
		LastChecked: lastChecked,
	})
}
