package handlers

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"agrireg/backend/database"
	"agrireg/backend/importer"
	"agrireg/backend/models"
)

// Helper to write JSON error responses
func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// Helper to write JSON success responses
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// isAllowedOrigin checks if the origin is permitted based on ALLOWED_ORIGINS env var or safe defaults.
func isAllowedOrigin(origin string) bool {
	if origin == "" {
		return false
	}

	allowedEnv := strings.TrimSpace(os.Getenv("ALLOWED_ORIGINS"))
	if allowedEnv != "" {
		if allowedEnv == "*" {
			return true
		}
		for _, o := range strings.Split(allowedEnv, ",") {
			if strings.EqualFold(strings.TrimSpace(o), origin) {
				return true
			}
		}
	}

	// Safe local dev defaults
	if strings.HasPrefix(origin, "http://localhost:") ||
		strings.HasPrefix(origin, "http://127.0.0.1:") ||
		strings.HasPrefix(origin, "https://localhost:") {
		return true
	}

	return false
}

// Enable CORS middleware
func EnableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		appEnv := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))

		if origin != "" {
			if isAllowedOrigin(origin) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
			} else if appEnv != "production" {
				// Permissive fallback only in development
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
			}
		}

		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next(w, r)
	}
}

// checkFarmAccess verifies role permissions and checks if the user is associated with the target farm
func checkFarmAccess(r *http.Request, farmID string, requiredRoles []string) (AuthenticatedUser, error) {
	authUser, ok := GetUserFromContext(r)
	if !ok {
		return AuthenticatedUser{}, errors.New("unauthorized: missing auth token")
	}

	roleOk := false
	for _, role := range requiredRoles {
		if authUser.Role == role {
			roleOk = true
			break
		}
	}
	if !roleOk {
		return authUser, fmt.Errorf("forbidden: insufficient role privilege (requires %v)", requiredRoles)
	}

	if authUser.Role == "admin" {
		return authUser, nil
	}

	if farmID != "" {
		associated := false
		for _, fID := range authUser.FarmIDs {
			if fID == farmID {
				associated = true
				break
			}
		}
		if !associated {
			return authUser, errors.New("forbidden: user not associated with this farm")
		}
	} else {
		return authUser, errors.New("forbidden: missing farm_id scope")
	}

	return authUser, nil
}

// Helper to update CSV import metadata in DB
func updateImportMetadata(filename string) {
	_, err := database.DB.Exec(`
		INSERT INTO import_metadata (key, value, updated_at)
		VALUES ('last_import_filename', $1, NOW())
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()
	`, filename)
	if err != nil {
		log.Printf("Failed to update import metadata in database: %v", err)
	}
}

// Pesticides Import Handler
func HandlePesticidesImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	authUser, ok := GetUserFromContext(r)
	if !ok || authUser.Role != "admin" {
		writeError(w, http.StatusForbidden, "Forbidden: Only administrators can import pesticides")
		return
	}

	url := r.URL.Query().Get("url")
	var count int
	var err error
	filename := "Ministry Open Data CSV"

	if url != "" {
		if lastIdx := strings.LastIndex(url, "/"); lastIdx != -1 {
			filename = url[lastIdx+1:]
		}
		count, err = importer.DownloadAndImportPesticides(url)
	} else {
		// Try fetching the latest official dataset URL from the Ministry
		latestURL, fetchErr := importer.FetchLatestPesticidesURL()
		if fetchErr != nil {
			log.Printf("Could not fetch latest Ministry URL online: %v", fetchErr)
			writeError(w, http.StatusBadGateway, fmt.Sprintf("Failed to contact Italian Ministry of Health website: %v. Please download and upload the CSV manually.", fetchErr))
			return
		}
		if lastIdx := strings.LastIndex(latestURL, "/"); lastIdx != -1 {
			filename = latestURL[lastIdx+1:]
		}
		count, err = importer.DownloadAndImportPesticides(latestURL)
	}

	if err != nil {
		log.Printf("Import error: %v", err)
		if strings.Contains(err.Error(), "URL validation failed") {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("Import failed: %v", err))
		return
	}

	updateImportMetadata(filename)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"count":   count,
		"message": "Pesticides database updated successfully",
	})
}

// Pesticides Upload Handler
func HandlePesticidesUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	authUser, ok := GetUserFromContext(r)
	if !ok || authUser.Role != "admin" {
		writeError(w, http.StatusForbidden, "Forbidden: Only administrators can upload pesticides")
		return
	}

	// Limit request body to 20MB to prevent DoS via unbounded stream
	r.Body = http.MaxBytesReader(w, r.Body, 20<<20)
	err := r.ParseMultipartForm(20 << 20) // #nosec G120 - bounded by http.MaxBytesReader
	if err != nil {
		writeError(w, http.StatusBadRequest, "File too large or failed to parse multipart form")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "Missing 'file' field in multipart form")
		return
	}
	defer file.Close()

	if !strings.HasSuffix(strings.ToLower(header.Filename), ".csv") {
		writeError(w, http.StatusBadRequest, "Only .csv files are supported")
		return
	}

	// Create a temp file to store the upload
	tempFile, err := os.CreateTemp("", "pesticide-upload-*.csv")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to create temp file")
		return
	}
	defer os.Remove(tempFile.Name())
	defer tempFile.Close()

	_, err = io.Copy(tempFile, file)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to save uploaded file")
		return
	}

	// Reset read pointer
	_, _ = tempFile.Seek(0, 0)

	// Run import
	count, err := importer.ImportPesticidesFromCSV(tempFile.Name())
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("CSV parsing/import failed: %v", err))
		return
	}

	updateImportMetadata(header.Filename)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"count":   count,
		"message": "Pesticides database updated successfully via CSV upload",
	})
}

// Pesticides Metadata Handler (Retrieves last imported CSV filename and timestamp)
func HandlePesticidesMetadata(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var filename string
	var updatedAt time.Time
	err := database.DB.QueryRow("SELECT value, updated_at FROM import_metadata WHERE key = 'last_import_filename'").Scan(&filename, &updatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusOK, map[string]interface{}{
				"filename":   "",
				"updated_at": "",
			})
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Output local time format
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"filename":   filename,
		"updated_at": updatedAt.Local().Format("2006-01-02 15:04:05"),
	})
}

// Farms Handler (GET & POST) - RBAC Protected
func HandleFarms(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	authUser, ok := GetUserFromContext(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Unauthorized: missing token")
		return
	}

	switch r.Method {
	case http.MethodGet:
		var rows *sql.Rows
		var err error

		if authUser.Role == "admin" {
			rows, err = db.Query("SELECT id, company_name, vat_number, tax_code, owner_name, address, municipality, postal_code, province, created_at, sian_status, sian_last_sync, pac_iban, legal_representative, rea_number, farm_type FROM farms")
		} else {
			// Retrieve only farms mapped to this specific user
			rows, err = db.Query(`
				SELECT f.id, f.company_name, f.vat_number, f.tax_code, f.owner_name, f.address, f.municipality, f.postal_code, f.province, f.created_at, f.sian_status, f.sian_last_sync, f.pac_iban, f.legal_representative, f.rea_number, f.farm_type
				FROM farms f 
				JOIN user_farms uf ON f.id = uf.farm_id 
				WHERE uf.user_id = $1
			`, authUser.UserID)
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		farms := []models.Farm{}
		for rows.Next() {
			var f models.Farm
			var vatNumberNull sql.NullString
			var taxCodeNull sql.NullString
			var addressNull sql.NullString
			var sianStatusNull sql.NullString
			var sianLastSyncNull sql.NullTime
			var pacIbanNull sql.NullString
			var legalRepNull sql.NullString
			var reaNumNull sql.NullString
			var farmTypeNull sql.NullString

			err := rows.Scan(&f.ID, &f.CompanyName, &vatNumberNull, &taxCodeNull, &f.OwnerName, &addressNull, &f.Municipality, &f.PostalCode, &f.Province, &f.CreatedAt,
				&sianStatusNull, &sianLastSyncNull, &pacIbanNull, &legalRepNull, &reaNumNull, &farmTypeNull)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			if vatNumberNull.Valid {
				f.VatNumber = vatNumberNull.String
			}
			if taxCodeNull.Valid {
				f.TaxCode = taxCodeNull.String
			}
			if addressNull.Valid {
				f.Address = addressNull.String
			}
			if sianStatusNull.Valid {
				f.SianStatus = sianStatusNull.String
			}
			if sianLastSyncNull.Valid {
				f.SianLastSync = sianLastSyncNull.Time.Format("2006-01-02 15:04:05")
			}
			if pacIbanNull.Valid {
				f.PacIban = pacIbanNull.String
			}
			if legalRepNull.Valid {
				f.LegalRepresentative = legalRepNull.String
			}
			if reaNumNull.Valid {
				f.ReaNumber = reaNumNull.String
			}
			f.FarmType = farmTypeNull.String
			if f.FarmType == "" {
				f.FarmType = "professional"
			}
			farms = append(farms, f)
		}
		writeJSON(w, http.StatusOK, farms)

	case http.MethodPost:
		// Only admin and owner can register/create new farms
		if authUser.Role != "admin" && authUser.Role != "owner" {
			writeError(w, http.StatusForbidden, "Forbidden: Only admins and owners can create farms")
			return
		}

		var f models.Farm
		if err := json.NewDecoder(r.Body).Decode(&f); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		if f.FarmType != "hobbyist" {
			f.FarmType = "professional"
		}

		if f.CompanyName == "" || (f.FarmType != "hobbyist" && f.VatNumber == "") || f.OwnerName == "" || f.Municipality == "" {
			writeError(w, http.StatusBadRequest, "Missing mandatory farm fields")
			return
		}

		var vatNumber *string
		trimmedVat := strings.TrimSpace(f.VatNumber)
		if trimmedVat != "" {
			vatNumber = &trimmedVat
		}

		var taxCode *string
		trimmedTaxCode := strings.TrimSpace(f.TaxCode)
		if trimmedTaxCode != "" {
			taxCode = &trimmedTaxCode
		}

		err := db.QueryRow(`
			INSERT INTO farms (company_name, vat_number, tax_code, owner_name, address, municipality, postal_code, province, sian_status, pac_iban, legal_representative, rea_number, farm_type)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
			RETURNING id, created_at
		`, f.CompanyName, vatNumber, taxCode, f.OwnerName, f.Address, f.Municipality, f.PostalCode, f.Province, f.SianStatus, f.PacIban, f.LegalRepresentative, f.ReaNumber, f.FarmType).Scan(&f.ID, &f.CreatedAt)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Auto-associate the creator to the newly created farm
		_, err = db.Exec(`
			INSERT INTO user_farms (user_id, farm_id)
			VALUES ($1, $2)
			ON CONFLICT DO NOTHING
		`, authUser.UserID, f.ID)
		if err != nil {
			log.Printf("Warning: failed to associate creator to new farm: %v", err)
		}

		writeJSON(w, http.StatusCreated, f)

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// Operators Handler - RBAC Protected
func HandleOperators(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	switch r.Method {
	case http.MethodGet:
		farmID := r.URL.Query().Get("farm_id")
		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator", "read_only"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		var rows *sql.Rows
		if farmID != "" {
			rows, err = db.Query(`
				SELECT id, farm_id, name, license_number, license_expiration_date,
				       fiscal_code, phone_number, email, operator_type,
				       license_issuance_date, license_attachment_path,
				       medical_expiration_date, safety_course_expiration_date, no_license_pfnpo, is_active,
				       created_at
				FROM operators
				WHERE farm_id = $1
			`, farmID)
		} else {
			rows, err = db.Query(`
				SELECT id, farm_id, name, license_number, license_expiration_date,
				       fiscal_code, phone_number, email, operator_type,
				       license_issuance_date, license_attachment_path,
				       medical_expiration_date, safety_course_expiration_date, no_license_pfnpo, is_active,
				       created_at
				FROM operators
			`)
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		ops := []models.Operator{}
		for rows.Next() {
			var o models.Operator
			var licNum sql.NullString
			var expTime sql.NullTime
			var fiscalCode sql.NullString
			var phoneNumber sql.NullString
			var email sql.NullString
			var opType sql.NullString
			var issuanceDate sql.NullTime
			var attachment sql.NullString
			var medicalExp sql.NullTime
			var safetyExp sql.NullTime

			err := rows.Scan(
				&o.ID, &o.FarmID, &o.Name, &licNum, &expTime,
				&fiscalCode, &phoneNumber, &email, &opType,
				&issuanceDate, &attachment, &medicalExp, &safetyExp, &o.NoLicensePfnpo, &o.IsActive,
				&o.CreatedAt,
			)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			o.LicenseNumber = licNum.String
			if expTime.Valid {
				o.LicenseExpirationDate = expTime.Time.Format("2006-01-02")
			}
			o.FiscalCode = fiscalCode.String
			o.PhoneNumber = phoneNumber.String
			o.Email = email.String
			o.OperatorType = opType.String
			if o.OperatorType == "" {
				o.OperatorType = "dipendente"
			}
			if issuanceDate.Valid {
				o.LicenseIssuanceDate = issuanceDate.Time.Format("2006-01-02")
			}
			o.LicenseAttachmentPath = attachment.String
			if medicalExp.Valid {
				o.MedicalExpirationDate = medicalExp.Time.Format("2006-01-02")
			}
			if safetyExp.Valid {
				o.SafetyCourseExpirationDate = safetyExp.Time.Format("2006-01-02")
			}
			ops = append(ops, o)
		}
		writeJSON(w, http.StatusOK, ops)

	case http.MethodPost:
		var o models.Operator
		if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		if o.FarmID == "" || o.Name == "" || (!o.NoLicensePfnpo && (o.LicenseNumber == "" || o.LicenseExpirationDate == "")) {
			writeError(w, http.StatusBadRequest, "Missing mandatory operator fields")
			return
		}

		// Only owner and admin can manage operators
		_, err := checkFarmAccess(r, o.FarmID, []string{"admin", "owner"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		var expDate interface{} = nil
		if o.LicenseExpirationDate != "" {
			d, err := time.Parse("2006-01-02", o.LicenseExpirationDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid license expiration date format (must be YYYY-MM-DD)")
				return
			}
			expDate = d
		}

		// Parse date fields
		var issuanceDate interface{} = nil
		if o.LicenseIssuanceDate != "" {
			d, err := time.Parse("2006-01-02", o.LicenseIssuanceDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid license issuance date format (must be YYYY-MM-DD)")
				return
			}
			issuanceDate = d
		}
		var medicalExp interface{} = nil
		if o.MedicalExpirationDate != "" {
			d, err := time.Parse("2006-01-02", o.MedicalExpirationDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid medical expiration date format (must be YYYY-MM-DD)")
				return
			}
			medicalExp = d
		}
		var safetyExp interface{} = nil
		if o.SafetyCourseExpirationDate != "" {
			d, err := time.Parse("2006-01-02", o.SafetyCourseExpirationDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid safety course expiration date format (must be YYYY-MM-DD)")
				return
			}
			safetyExp = d
		}
		if o.OperatorType == "" {
			o.OperatorType = "dipendente"
		}
		o.IsActive = true // New operators are active by default

		err = db.QueryRow(`
			INSERT INTO operators (
				farm_id, name, license_number, license_expiration_date,
				fiscal_code, phone_number, email, operator_type,
				license_issuance_date, license_attachment_path,
				medical_expiration_date, safety_course_expiration_date, no_license_pfnpo, is_active
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
			RETURNING id, created_at
		`, o.FarmID, o.Name, o.LicenseNumber, expDate,
		   o.FiscalCode, o.PhoneNumber, o.Email, o.OperatorType,
		   issuanceDate, o.LicenseAttachmentPath, medicalExp, safetyExp, o.NoLicensePfnpo, o.IsActive).Scan(&o.ID, &o.CreatedAt)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, o)

	case http.MethodPut:
		var o models.Operator
		if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		if o.ID == "" || o.FarmID == "" || o.Name == "" || (!o.NoLicensePfnpo && (o.LicenseNumber == "" || o.LicenseExpirationDate == "")) {
			writeError(w, http.StatusBadRequest, "Missing mandatory operator fields")
			return
		}

		// Only owner and admin can manage operators
		_, err := checkFarmAccess(r, o.FarmID, []string{"admin", "owner"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		var expDate interface{} = nil
		if o.LicenseExpirationDate != "" {
			d, err := time.Parse("2006-01-02", o.LicenseExpirationDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid license expiration date format (must be YYYY-MM-DD)")
				return
			}
			expDate = d
		}

		// Parse date fields
		var issuanceDate interface{} = nil
		if o.LicenseIssuanceDate != "" {
			d, err := time.Parse("2006-01-02", o.LicenseIssuanceDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid license issuance date format (must be YYYY-MM-DD)")
				return
			}
			issuanceDate = d
		}
		var medicalExp interface{} = nil
		if o.MedicalExpirationDate != "" {
			d, err := time.Parse("2006-01-02", o.MedicalExpirationDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid medical expiration date format (must be YYYY-MM-DD)")
				return
			}
			medicalExp = d
		}
		var safetyExp interface{} = nil
		if o.SafetyCourseExpirationDate != "" {
			d, err := time.Parse("2006-01-02", o.SafetyCourseExpirationDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid safety course expiration date format (must be YYYY-MM-DD)")
				return
			}
			safetyExp = d
		}
		if o.OperatorType == "" {
			o.OperatorType = "dipendente"
		}

		_, err = db.Exec(`
			UPDATE operators
			SET name = $1, license_number = $2, license_expiration_date = $3,
			    fiscal_code = $4, phone_number = $5, email = $6, operator_type = $7,
			    license_issuance_date = $8, license_attachment_path = $9,
			    medical_expiration_date = $10, safety_course_expiration_date = $11,
			    no_license_pfnpo = $12, is_active = $13
			WHERE id = $14 AND farm_id = $15
		`, o.Name, o.LicenseNumber, expDate,
		   o.FiscalCode, o.PhoneNumber, o.Email, o.OperatorType,
		   issuanceDate, o.LicenseAttachmentPath, medicalExp, safetyExp,
		   o.NoLicensePfnpo, o.IsActive, o.ID, o.FarmID)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, o)

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		farmID := r.URL.Query().Get("farm_id")
		if id == "" || farmID == "" {
			writeError(w, http.StatusBadRequest, "Missing id or farm_id parameter")
			return
		}

		// Only owner and admin can manage operators
		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		_, err = db.Exec("DELETE FROM operators WHERE id = $1 AND farm_id = $2", id, farmID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// Sprayers Handler - RBAC Protected
func HandleSprayers(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	switch r.Method {
	case http.MethodGet:
		farmID := r.URL.Query().Get("farm_id")
		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator", "read_only"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		var rows *sql.Rows
		if farmID != "" {
			rows, err = db.Query("SELECT id, farm_id, brand, model, last_calibration_date, average_water_volume, sprayer_type, tank_capacity_liters, serial_number, calibration_certificate_num, next_calibration_date, created_at FROM sprayers WHERE farm_id = $1", farmID)
		} else {
			rows, err = db.Query("SELECT id, farm_id, brand, model, last_calibration_date, average_water_volume, sprayer_type, tank_capacity_liters, serial_number, calibration_certificate_num, next_calibration_date, created_at FROM sprayers")
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		sprayers := []models.Sprayer{}
		for rows.Next() {
			var s models.Sprayer
			var calDate time.Time
			var nextCalDate sql.NullTime
			var sType sql.NullString
			var capLiters sql.NullFloat64
			var sNum sql.NullString
			var certNum sql.NullString
			err := rows.Scan(&s.ID, &s.FarmID, &s.Brand, &s.Model, &calDate, &s.AverageWaterVolume, &sType, &capLiters, &sNum, &certNum, &nextCalDate, &s.CreatedAt)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			s.LastCalibrationDate = calDate.Format("2006-01-02")
			s.SprayerType = sType.String
			s.TankCapacityLiters = capLiters.Float64
			s.SerialNumber = sNum.String
			s.CalibrationCertificateNum = certNum.String
			if nextCalDate.Valid {
				s.NextCalibrationDate = nextCalDate.Time.Format("2006-01-02")
			}
			sprayers = append(sprayers, s)
		}
		writeJSON(w, http.StatusOK, sprayers)

	case http.MethodPost:
		var s models.Sprayer
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		if s.FarmID == "" || s.Brand == "" || s.Model == "" || s.LastCalibrationDate == "" {
			writeError(w, http.StatusBadRequest, "Missing mandatory sprayer fields")
			return
		}

		// Only owner and admin can manage machinery
		_, err := checkFarmAccess(r, s.FarmID, []string{"admin", "owner"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		calDate, err := time.Parse("2006-01-02", s.LastCalibrationDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid last calibration date format (must be YYYY-MM-DD)")
			return
		}

		var nextCalDate sql.NullTime
		if s.NextCalibrationDate != "" {
			parsedNext, err := time.Parse("2006-01-02", s.NextCalibrationDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid next calibration date format (must be YYYY-MM-DD)")
				return
			}
			nextCalDate.Time = parsedNext
			nextCalDate.Valid = true
		} else {
			nextCalDate.Time = calDate.AddDate(3, 0, 0)
			nextCalDate.Valid = true
		}

		err = db.QueryRow(`
			INSERT INTO sprayers (farm_id, brand, model, last_calibration_date, average_water_volume, sprayer_type, tank_capacity_liters, serial_number, calibration_certificate_num, next_calibration_date)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING id, next_calibration_date, created_at
		`, s.FarmID, s.Brand, s.Model, calDate, s.AverageWaterVolume, s.SprayerType, s.TankCapacityLiters, s.SerialNumber, s.CalibrationCertificateNum, nextCalDate).Scan(&s.ID, &nextCalDate, &s.CreatedAt)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if nextCalDate.Valid {
			s.NextCalibrationDate = nextCalDate.Time.Format("2006-01-02")
		}
		writeJSON(w, http.StatusCreated, s)

	case http.MethodPut:
		var s models.Sprayer
		if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		if s.ID == "" || s.FarmID == "" || s.Brand == "" || s.Model == "" || s.LastCalibrationDate == "" {
			writeError(w, http.StatusBadRequest, "Missing mandatory sprayer fields")
			return
		}

		// Only owner and admin can manage machinery
		_, err := checkFarmAccess(r, s.FarmID, []string{"admin", "owner"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		calDate, err := time.Parse("2006-01-02", s.LastCalibrationDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid last calibration date format (must be YYYY-MM-DD)")
			return
		}

		var nextCalDate sql.NullTime
		if s.NextCalibrationDate != "" {
			parsedNext, err := time.Parse("2006-01-02", s.NextCalibrationDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid next calibration date format (must be YYYY-MM-DD)")
				return
			}
			nextCalDate.Time = parsedNext
			nextCalDate.Valid = true
		} else {
			nextCalDate.Time = calDate.AddDate(3, 0, 0)
			nextCalDate.Valid = true
		}

		_, err = db.Exec(`
			UPDATE sprayers 
			SET brand = $1, model = $2, last_calibration_date = $3, average_water_volume = $4, sprayer_type = $5, tank_capacity_liters = $6, serial_number = $7, calibration_certificate_num = $8, next_calibration_date = $9
			WHERE id = $10 AND farm_id = $11
		`, s.Brand, s.Model, calDate, s.AverageWaterVolume, s.SprayerType, s.TankCapacityLiters, s.SerialNumber, s.CalibrationCertificateNum, nextCalDate, s.ID, s.FarmID)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, s)

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		farmID := r.URL.Query().Get("farm_id")
		if id == "" || farmID == "" {
			writeError(w, http.StatusBadRequest, "Missing id or farm_id parameter")
			return
		}

		// Only owner and admin can manage machinery
		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		_, err = db.Exec("DELETE FROM sprayers WHERE id = $1 AND farm_id = $2", id, farmID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// Tractors Handler - RBAC Protected
func HandleTractors(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	switch r.Method {
	case http.MethodGet:
		farmID := r.URL.Query().Get("farm_id")
		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator", "read_only"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		var rows *sql.Rows
		if farmID != "" {
			rows, err = db.Query(`
				SELECT id, farm_id, brand, model, license_plate, serial_number, year, power_hp, traction_type, fuel_type, 
				       hourly_consumption, insurance_expiration_date, last_revision_date, next_revision_date, uma_code, 
				       working_hours, last_service_hours, next_service_hours, status, created_at 
				FROM tractors WHERE farm_id = $1`, farmID)
		} else {
			rows, err = db.Query(`
				SELECT id, farm_id, brand, model, license_plate, serial_number, year, power_hp, traction_type, fuel_type, 
				       hourly_consumption, insurance_expiration_date, last_revision_date, next_revision_date, uma_code, 
				       working_hours, last_service_hours, next_service_hours, status, created_at 
				FROM tractors`)
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		tractors := []models.Tractor{}
		for rows.Next() {
			var t models.Tractor
			var insExp sql.NullTime
			var lastRev sql.NullTime
			var nextRev sql.NullTime
			var lp sql.NullString
			var sn sql.NullString
			var yr sql.NullInt64
			var hp sql.NullFloat64
			var tt sql.NullString
			var ft sql.NullString
			var hc sql.NullFloat64
			var uc sql.NullString
			var wh sql.NullFloat64
			var lsh sql.NullFloat64
			var nsh sql.NullFloat64
			var st sql.NullString

			err := rows.Scan(
				&t.ID, &t.FarmID, &t.Brand, &t.Model, &lp, &sn, &yr, &hp, &tt, &ft,
				&hc, &insExp, &lastRev, &nextRev, &uc, &wh, &lsh, &nsh, &st, &t.CreatedAt,
			)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			t.LicensePlate = lp.String
			t.SerialNumber = sn.String
			t.Year = int(yr.Int64)
			t.PowerHP = hp.Float64
			t.TractionType = tt.String
			t.FuelType = ft.String
			t.HourlyConsumption = hc.Float64
			t.UmaCode = uc.String
			t.WorkingHours = wh.Float64
			t.LastServiceHours = lsh.Float64
			t.NextServiceHours = nsh.Float64
			t.Status = st.String

			if insExp.Valid {
				t.InsuranceExpirationDate = insExp.Time.Format("2006-01-02")
			}
			if lastRev.Valid {
				t.LastRevisionDate = lastRev.Time.Format("2006-01-02")
			}
			if nextRev.Valid {
				t.NextRevisionDate = nextRev.Time.Format("2006-01-02")
			}
			tractors = append(tractors, t)
		}
		writeJSON(w, http.StatusOK, tractors)

	case http.MethodPost:
		var t models.Tractor
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		if t.FarmID == "" || t.Brand == "" || t.Model == "" {
			writeError(w, http.StatusBadRequest, "Missing mandatory tractor fields")
			return
		}

		// Only owner and admin can manage machinery
		_, err := checkFarmAccess(r, t.FarmID, []string{"admin", "owner"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		var insExp, lastRev, nextRev sql.NullTime
		if t.InsuranceExpirationDate != "" {
			parsed, err := time.Parse("2006-01-02", t.InsuranceExpirationDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid insurance expiration date format")
				return
			}
			insExp.Time = parsed
			insExp.Valid = true
		}
		if t.LastRevisionDate != "" {
			parsed, err := time.Parse("2006-01-02", t.LastRevisionDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid last revision date format")
				return
			}
			lastRev.Time = parsed
			lastRev.Valid = true
		}
		if t.NextRevisionDate != "" {
			parsed, err := time.Parse("2006-01-02", t.NextRevisionDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid next revision date format")
				return
			}
			nextRev.Time = parsed
			nextRev.Valid = true
		}

		err = db.QueryRow(`
			INSERT INTO tractors (
				farm_id, brand, model, license_plate, serial_number, year, power_hp, traction_type, fuel_type, 
				hourly_consumption, insurance_expiration_date, last_revision_date, next_revision_date, uma_code, 
				working_hours, last_service_hours, next_service_hours, status
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
			RETURNING id, created_at
		`, t.FarmID, t.Brand, t.Model, t.LicensePlate, t.SerialNumber, t.Year, t.PowerHP, t.TractionType, t.FuelType,
			t.HourlyConsumption, insExp, lastRev, nextRev, t.UmaCode,
			t.WorkingHours, t.LastServiceHours, t.NextServiceHours, t.Status).Scan(&t.ID, &t.CreatedAt)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, t)

	case http.MethodPut:
		var t models.Tractor
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		if t.ID == "" || t.FarmID == "" || t.Brand == "" || t.Model == "" {
			writeError(w, http.StatusBadRequest, "Missing mandatory tractor fields")
			return
		}

		// Only owner and admin can manage machinery
		_, err := checkFarmAccess(r, t.FarmID, []string{"admin", "owner"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		var insExp, lastRev, nextRev sql.NullTime
		if t.InsuranceExpirationDate != "" {
			parsed, err := time.Parse("2006-01-02", t.InsuranceExpirationDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid insurance expiration date format")
				return
			}
			insExp.Time = parsed
			insExp.Valid = true
		}
		if t.LastRevisionDate != "" {
			parsed, err := time.Parse("2006-01-02", t.LastRevisionDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid last revision date format")
				return
			}
			lastRev.Time = parsed
			lastRev.Valid = true
		}
		if t.NextRevisionDate != "" {
			parsed, err := time.Parse("2006-01-02", t.NextRevisionDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid next revision date format")
				return
			}
			nextRev.Time = parsed
			nextRev.Valid = true
		}

		_, err = db.Exec(`
			UPDATE tractors 
			SET brand = $1, model = $2, license_plate = $3, serial_number = $4, year = $5, power_hp = $6, 
			    traction_type = $7, fuel_type = $8, hourly_consumption = $9, insurance_expiration_date = $10, 
			    last_revision_date = $11, next_revision_date = $12, uma_code = $13, working_hours = $14, 
			    last_service_hours = $15, next_service_hours = $16, status = $17
			WHERE id = $18 AND farm_id = $19
		`, t.Brand, t.Model, t.LicensePlate, t.SerialNumber, t.Year, t.PowerHP, t.TractionType, t.FuelType,
			t.HourlyConsumption, insExp, lastRev, nextRev, t.UmaCode,
			t.WorkingHours, t.LastServiceHours, t.NextServiceHours, t.Status, t.ID, t.FarmID)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, t)

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		farmID := r.URL.Query().Get("farm_id")
		if id == "" || farmID == "" {
			writeError(w, http.StatusBadRequest, "Missing id or farm_id parameter")
			return
		}

		// Only owner and admin can manage machinery
		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		_, err = db.Exec("DELETE FROM tractors WHERE id = $1 AND farm_id = $2", id, farmID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// Plots Handler (GET & POST) with PostGIS polygon geometries support - RBAC Protected
func HandlePlots(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	switch r.Method {
	case http.MethodGet:
		farmID := r.URL.Query().Get("farm_id")
		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator", "read_only"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		var rows *sql.Rows
		query := `SELECT id, farm_id, gsaa_code, name, municipality, cadastral_sheet, cadastral_parcel, area_hectares, 
		          soil_type, irrigation_type, cultivation_regime, is_nitrate_vulnerable,
		          possession_type, contract_registration_number, contract_start_date, contract_end_date,
		          ST_AsText(geom) as wkt_geom, created_at FROM plots`
		
		if farmID != "" {
			rows, err = db.Query(query+" WHERE farm_id = $1", farmID)
		} else {
			rows, err = db.Query(query)
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		plots := []models.Plot{}
		for rows.Next() {
			var p models.Plot
			var gsaa sql.NullString
			var soil sql.NullString
			var irrigation sql.NullString
			var regime sql.NullString
			var isNitrate sql.NullBool
			var possessionNull sql.NullString
			var contractRegNull sql.NullString
			var contractStartNull sql.NullTime
			var contractEndNull sql.NullTime
			var wkt sql.NullString
			err := rows.Scan(&p.ID, &p.FarmID, &gsaa, &p.Name, &p.Municipality, &p.CadastralSheet, &p.CadastralParcel, &p.AreaHectares, 
				&soil, &irrigation, &regime, &isNitrate, &possessionNull, &contractRegNull, &contractStartNull, &contractEndNull, &wkt, &p.CreatedAt)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			p.GsaaCode = gsaa.String
			p.SoilType = soil.String
			p.IrrigationType = irrigation.String
			p.CultivationRegime = regime.String
			p.IsNitrateVulnerable = isNitrate.Bool
			p.WKTGeom = wkt.String
			if possessionNull.Valid {
				p.PossessionType = possessionNull.String
			}
			if contractRegNull.Valid {
				p.ContractRegistrationNumber = contractRegNull.String
			}
			if contractStartNull.Valid {
				p.ContractStartDate = contractStartNull.Time.Format("2006-01-02")
			}
			if contractEndNull.Valid {
				p.ContractEndDate = contractEndNull.Time.Format("2006-01-02")
			}
			plots = append(plots, p)
		}
		writeJSON(w, http.StatusOK, plots)

	case http.MethodPost:
		var p models.Plot
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		if p.FarmID == "" || p.Name == "" || p.Municipality == "" || p.CadastralSheet == "" || p.CadastralParcel == "" || p.AreaHectares <= 0 {
			writeError(w, http.StatusBadRequest, "Missing or invalid mandatory plot fields")
			return
		}

		// Only owner and admin can manage land plots
		_, err := checkFarmAccess(r, p.FarmID, []string{"admin", "owner"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		var contractStart *time.Time
		if p.ContractStartDate != "" {
			t, err := time.Parse("2006-01-02", p.ContractStartDate)
			if err == nil {
				contractStart = &t
			}
		}
		var contractEnd *time.Time
		if p.ContractEndDate != "" {
			t, err := time.Parse("2006-01-02", p.ContractEndDate)
			if err == nil {
				contractEnd = &t
			}
		}

		// Insert with PostGIS polygon geometry if WKT is provided
		if p.WKTGeom != "" {
			err = db.QueryRow(`
				INSERT INTO plots (farm_id, gsaa_code, name, municipality, cadastral_sheet, cadastral_parcel, area_hectares, soil_type, irrigation_type, cultivation_regime, is_nitrate_vulnerable, possession_type, contract_registration_number, contract_start_date, contract_end_date, geom)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, ST_GeomFromText($16, 4326))
				RETURNING id, created_at
			`, p.FarmID, p.GsaaCode, p.Name, p.Municipality, p.CadastralSheet, p.CadastralParcel, p.AreaHectares, p.SoilType, p.IrrigationType, p.CultivationRegime, p.IsNitrateVulnerable, p.PossessionType, p.ContractRegistrationNumber, contractStart, contractEnd, p.WKTGeom).Scan(&p.ID, &p.CreatedAt)
		} else {
			err = db.QueryRow(`
				INSERT INTO plots (farm_id, gsaa_code, name, municipality, cadastral_sheet, cadastral_parcel, area_hectares, soil_type, irrigation_type, cultivation_regime, is_nitrate_vulnerable, possession_type, contract_registration_number, contract_start_date, contract_end_date)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
				RETURNING id, created_at
			`, p.FarmID, p.GsaaCode, p.Name, p.Municipality, p.CadastralSheet, p.CadastralParcel, p.AreaHectares, p.SoilType, p.IrrigationType, p.CultivationRegime, p.IsNitrateVulnerable, p.PossessionType, p.ContractRegistrationNumber, contractStart, contractEnd).Scan(&p.ID, &p.CreatedAt)
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, p)

	case http.MethodPut:
		var p models.Plot
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		if p.ID == "" || p.FarmID == "" || p.Name == "" || p.Municipality == "" || p.CadastralSheet == "" || p.CadastralParcel == "" || p.AreaHectares <= 0 {
			writeError(w, http.StatusBadRequest, "Missing or invalid mandatory plot fields")
			return
		}

		// Only owner and admin can manage land plots
		_, err := checkFarmAccess(r, p.FarmID, []string{"admin", "owner"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		var contractStart *time.Time
		if p.ContractStartDate != "" {
			t, err := time.Parse("2006-01-02", p.ContractStartDate)
			if err == nil {
				contractStart = &t
			}
		}
		var contractEnd *time.Time
		if p.ContractEndDate != "" {
			t, err := time.Parse("2006-01-02", p.ContractEndDate)
			if err == nil {
				contractEnd = &t
			}
		}

		// Update with PostGIS polygon geometry if WKT is provided
		if p.WKTGeom != "" {
			_, err = db.Exec(`
				UPDATE plots 
				SET farm_id = $1, gsaa_code = $2, name = $3, municipality = $4, cadastral_sheet = $5, cadastral_parcel = $6, area_hectares = $7, 
				    soil_type = $8, irrigation_type = $9, cultivation_regime = $10, is_nitrate_vulnerable = $11, 
				    possession_type = $12, contract_registration_number = $13, contract_start_date = $14, contract_end_date = $15,
				    geom = ST_GeomFromText($16, 4326)
				WHERE id = $17
			`, p.FarmID, p.GsaaCode, p.Name, p.Municipality, p.CadastralSheet, p.CadastralParcel, p.AreaHectares, p.SoilType, p.IrrigationType, p.CultivationRegime, p.IsNitrateVulnerable, p.PossessionType, p.ContractRegistrationNumber, contractStart, contractEnd, p.WKTGeom, p.ID)
		} else {
			_, err = db.Exec(`
				UPDATE plots 
				SET farm_id = $1, gsaa_code = $2, name = $3, municipality = $4, cadastral_sheet = $5, cadastral_parcel = $6, area_hectares = $7, 
				    soil_type = $8, irrigation_type = $9, cultivation_regime = $10, is_nitrate_vulnerable = $11, 
				    possession_type = $12, contract_registration_number = $13, contract_start_date = $14, contract_end_date = $15,
				    geom = NULL
				WHERE id = $16
			`, p.FarmID, p.GsaaCode, p.Name, p.Municipality, p.CadastralSheet, p.CadastralParcel, p.AreaHectares, p.SoilType, p.IrrigationType, p.CultivationRegime, p.IsNitrateVulnerable, p.PossessionType, p.ContractRegistrationNumber, contractStart, contractEnd, p.ID)
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, p)

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		if id == "" {
			writeError(w, http.StatusBadRequest, "Missing plot id parameter")
			return
		}

		// Fetch farm_id to verify access
		var farmID string
		err := db.QueryRow("SELECT farm_id FROM plots WHERE id = $1", id).Scan(&farmID)
		if err != nil {
			if err == sql.ErrNoRows {
				writeError(w, http.StatusNotFound, "Plot not found")
			} else {
				writeError(w, http.StatusInternalServerError, err.Error())
			}
			return
		}

		_, err = checkFarmAccess(r, farmID, []string{"admin", "owner"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		_, err = db.Exec("DELETE FROM plots WHERE id = $1", id)
		if err != nil {
			errStr := err.Error()
			if strings.Contains(errStr, "treatments_plot_id_fkey") {
				writeError(w, http.StatusConflict, "Impossibile eliminare il lotto: sono presenti trattamenti fitosanitari registrati su questo terreno. Elimina prima i trattamenti associati.")
				return
			}
			if strings.Contains(errStr, "violates foreign key constraint") {
				writeError(w, http.StatusConflict, "Impossibile eliminare il lotto: ci sono altre registrazioni collegate a questo terreno.")
				return
			}
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "success", "message": "Plot deleted successfully"})

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// PlotCrops Handler (GET, POST, PUT, DELETE) - RBAC Protected
func HandlePlotCrops(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	switch r.Method {
	case http.MethodGet:
		plotID := r.URL.Query().Get("plot_id")
		farmID := r.URL.Query().Get("farm_id")

		if plotID == "" && farmID == "" {
			writeError(w, http.StatusBadRequest, "Missing plot_id or farm_id parameter")
			return
		}

		// Verify farm access
		var err error
		var finalFarmID string
		if farmID != "" {
			finalFarmID = farmID
		} else {
			err = db.QueryRow("SELECT farm_id FROM plots WHERE id = $1", plotID).Scan(&finalFarmID)
			if err != nil {
				if err == sql.ErrNoRows {
					writeError(w, http.StatusNotFound, "Plot not found")
				} else {
					writeError(w, http.StatusInternalServerError, err.Error())
				}
				return
			}
		}

		_, err = checkFarmAccess(r, finalFarmID, []string{"admin", "owner", "operator", "read_only"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		var rows *sql.Rows
		var query string
		if plotID != "" {
			query = `SELECT id, plot_id, crop_name, crop_eppo_code, area_hectares, sowing_date, harvest_date, status, ST_AsText(geom), created_at 
			         FROM plot_crops WHERE plot_id = $1 ORDER BY status ASC, sowing_date DESC`
			rows, err = db.Query(query, plotID)
		} else {
			query = `SELECT pc.id, pc.plot_id, pc.crop_name, pc.crop_eppo_code, pc.area_hectares, pc.sowing_date, pc.harvest_date, pc.status, ST_AsText(pc.geom), pc.created_at 
			         FROM plot_crops pc JOIN plots p ON pc.plot_id = p.id WHERE p.farm_id = $1 ORDER BY pc.status ASC, pc.sowing_date DESC`
			rows, err = db.Query(query, finalFarmID)
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		crops := []models.PlotCrop{}
		for rows.Next() {
			var c models.PlotCrop
			var eppo sql.NullString
			var sowing sql.NullTime
			var harvest sql.NullTime
			var geom sql.NullString
			err := rows.Scan(&c.ID, &c.PlotID, &c.CropName, &eppo, &c.AreaHectares, &sowing, &harvest, &c.Status, &geom, &c.CreatedAt)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			c.CropEPPOCode = eppo.String
			if sowing.Valid {
				c.SowingDate = sowing.Time.Format("2006-01-02")
			} else {
				c.SowingDate = ""
			}
			if harvest.Valid {
				c.HarvestDate = harvest.Time.Format("2006-01-02")
			} else {
				c.HarvestDate = ""
			}
			c.WKTGeom = geom.String
			crops = append(crops, c)
		}
		writeJSON(w, http.StatusOK, crops)

	case http.MethodPost:
		var c models.PlotCrop
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		if c.PlotID == "" || c.CropName == "" || c.AreaHectares <= 0 {
			writeError(w, http.StatusBadRequest, "Missing or invalid mandatory crop fields")
			return
		}

		// Retrieve farm_id and area_hectares in a single query
		var farmID string
		var totalArea float64
		err := db.QueryRow("SELECT farm_id, area_hectares FROM plots WHERE id = $1", c.PlotID).Scan(&farmID, &totalArea)
		if err != nil {
			if err == sql.ErrNoRows {
				writeError(w, http.StatusNotFound, "Plot not found")
			} else {
				writeError(w, http.StatusInternalServerError, err.Error())
			}
			return
		}

		_, err = checkFarmAccess(r, farmID, []string{"admin", "owner"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		// Check area constraint: sum of active crops + new crop area <= total plot area
		var activeCropsArea float64
		err = db.QueryRow("SELECT COALESCE(SUM(area_hectares), 0) FROM plot_crops WHERE plot_id = $1 AND status = 'active'", c.PlotID).Scan(&activeCropsArea)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		if activeCropsArea+c.AreaHectares > totalArea {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("Area insufficiente: la superficie attiva (%.4f ha) e la nuova coltura (%.4f ha) superano l'area totale del lotto (%.4f ha)", activeCropsArea, c.AreaHectares, totalArea))
			return
		}

		// Insert
		var eppo interface{} = nil
		if c.CropEPPOCode != "" {
			eppo = c.CropEPPOCode
		}

		var sowing interface{} = nil
		if c.SowingDate != "" {
			sowing = c.SowingDate
		}

		var geom interface{} = nil
		if c.WKTGeom != "" {
			geom = c.WKTGeom
		}

		if geom != nil {
			err = db.QueryRow(`
				INSERT INTO plot_crops (plot_id, crop_name, crop_eppo_code, area_hectares, sowing_date, status, geom)
				VALUES ($1, $2, $3, $4, $5, 'active', ST_GeomFromText($6, 4326))
				RETURNING id, status, created_at
			`, c.PlotID, c.CropName, eppo, c.AreaHectares, sowing, geom).Scan(&c.ID, &c.Status, &c.CreatedAt)
		} else {
			err = db.QueryRow(`
				INSERT INTO plot_crops (plot_id, crop_name, crop_eppo_code, area_hectares, sowing_date, status, geom)
				VALUES ($1, $2, $3, $4, $5, 'active', NULL)
				RETURNING id, status, created_at
			`, c.PlotID, c.CropName, eppo, c.AreaHectares, sowing).Scan(&c.ID, &c.Status, &c.CreatedAt)
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, c)

	case http.MethodPut:
		var c models.PlotCrop
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		if c.ID == "" || c.PlotID == "" || c.CropName == "" || c.AreaHectares <= 0 {
			writeError(w, http.StatusBadRequest, "Missing or invalid mandatory crop fields")
			return
		}

		// Retrieve farm_id and area_hectares in a single query
		var farmID string
		var totalArea float64
		err := db.QueryRow("SELECT farm_id, area_hectares FROM plots WHERE id = $1", c.PlotID).Scan(&farmID, &totalArea)
		if err != nil {
			if err == sql.ErrNoRows {
				writeError(w, http.StatusNotFound, "Plot not found")
			} else {
				writeError(w, http.StatusInternalServerError, err.Error())
			}
			return
		}

		_, err = checkFarmAccess(r, farmID, []string{"admin", "owner"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		// Check area constraint: sum of other active crops + updated crop area <= total plot area
		if c.Status == "active" {
			var otherActiveArea float64
			err = db.QueryRow("SELECT COALESCE(SUM(area_hectares), 0) FROM plot_crops WHERE plot_id = $1 AND status = 'active' AND id != $2", c.PlotID, c.ID).Scan(&otherActiveArea)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}

			if otherActiveArea+c.AreaHectares > totalArea {
				writeError(w, http.StatusBadRequest, fmt.Sprintf("Area insufficiente: la superficie attiva degli altri lotti (%.4f ha) e la coltura modificata (%.4f ha) superano l'area totale del lotto (%.4f ha)", otherActiveArea, c.AreaHectares, totalArea))
				return
			}
		}

		// Update
		var eppo interface{} = nil
		if c.CropEPPOCode != "" {
			eppo = c.CropEPPOCode
		}
		var sowing interface{} = nil
		if c.SowingDate != "" {
			sowing = c.SowingDate
		}
		var harvest interface{} = nil
		if c.HarvestDate != "" {
			harvest = c.HarvestDate
		}

		var geom interface{} = nil
		if c.WKTGeom != "" {
			geom = c.WKTGeom
		}

		if geom != nil {
			_, err = db.Exec(`
				UPDATE plot_crops 
				SET crop_name = $1, crop_eppo_code = $2, area_hectares = $3, sowing_date = $4, harvest_date = $5, status = $6, geom = ST_GeomFromText($7, 4326)
				WHERE id = $8
			`, c.CropName, eppo, c.AreaHectares, sowing, harvest, c.Status, geom, c.ID)
		} else {
			_, err = db.Exec(`
				UPDATE plot_crops 
				SET crop_name = $1, crop_eppo_code = $2, area_hectares = $3, sowing_date = $4, harvest_date = $5, status = $6, geom = NULL
				WHERE id = $7
			`, c.CropName, eppo, c.AreaHectares, sowing, harvest, c.Status, c.ID)
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, c)

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		farmID := r.URL.Query().Get("farm_id")

		if id == "" || farmID == "" {
			writeError(w, http.StatusBadRequest, "Missing crop id or farm_id parameter")
			return
		}

		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		// Check that the plot_crop actually belongs to the farm before deleting
		var count int
		err = db.QueryRow(`
			SELECT COUNT(*) FROM plot_crops pc 
			JOIN plots p ON pc.plot_id = p.id 
			WHERE pc.id = $1 AND p.farm_id = $2
		`, id, farmID).Scan(&count)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		if count == 0 {
			writeError(w, http.StatusNotFound, "Crop not found or does not belong to the active farm")
			return
		}

		_, err = db.Exec("DELETE FROM plot_crops WHERE id = $1", id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "success", "message": "Plot crop deleted successfully"})

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// Pesticides Search/Catalog Handler (with dynamic sorting and pagination)
func HandlePesticides(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	if r.Method == http.MethodDelete {
		authUser, ok := GetUserFromContext(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}
		if authUser.Role != "admin" {
			writeError(w, http.StatusForbidden, "Forbidden: only admins can delete catalog entries")
			return
		}

		regStr := r.URL.Query().Get("registration_number")
		regNum, err := strconv.Atoi(regStr)
		if err != nil || regNum <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid registration_number parameter")
			return
		}

		var treatCount, purchaseCount int
		_ = db.QueryRow("SELECT COUNT(*) FROM treatments WHERE registration_number = $1", regNum).Scan(&treatCount)
		_ = db.QueryRow("SELECT COUNT(*) FROM purchases WHERE registration_number = $1", regNum).Scan(&purchaseCount)
		if treatCount > 0 || purchaseCount > 0 {
			writeError(w, http.StatusConflict, "Cannot delete pesticide: it is referenced by existing treatments or inventory purchases")
			return
		}

		_, _ = db.Exec("DELETE FROM barcode_mappings WHERE registration_number = $1", regNum)
		res, err := db.Exec("DELETE FROM pesticides WHERE registration_number = $1", regNum)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		rowsAff, _ := res.RowsAffected()
		if rowsAff == 0 {
			writeError(w, http.StatusNotFound, "Pesticide not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	searchQuery := r.URL.Query().Get("search")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")
	sortBy := r.URL.Query().Get("sort")
	sortOrder := r.URL.Query().Get("order")

	limit := 100000 // default limit
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}
	// Safety ceiling for performance
	if limit > 150000 {
		limit = 150000
	}

	offset := 0
	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	// Validate sort field
	orderField := "commercial_name"
	if sortBy == "registration_number" || sortBy == "reg_num" {
		orderField = "registration_number"
	}

	// Validate sort order
	direction := "ASC"
	if strings.ToLower(sortOrder) == "desc" {
		direction = "DESC"
	}

	var rows *sql.Rows
	var err error

	if searchQuery != "" {
		likePattern := "%" + searchQuery + "%"
		query := fmt.Sprintf(`
			SELECT registration_number, commercial_name, active_substances, registration_date, revocation_date, 
			       safety_interval_days, hazard_classification, safety_instructions, last_updated 
			FROM pesticides 
			WHERE commercial_name ILIKE $1 OR active_substances ILIKE $1 OR CAST(registration_number AS TEXT) ILIKE $1
			ORDER BY %s %s
			LIMIT $2 OFFSET $3
		`, orderField, direction)
		rows, err = db.Query(query, likePattern, limit, offset)
	} else {
		query := fmt.Sprintf(`
			SELECT registration_number, commercial_name, active_substances, registration_date, revocation_date, 
			       safety_interval_days, hazard_classification, safety_instructions, last_updated 
			FROM pesticides
			ORDER BY %s %s
			LIMIT $1 OFFSET $2
		`, orderField, direction)
		rows, err = db.Query(query, limit, offset)
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	list := []models.Pesticide{}
	for rows.Next() {
		var p models.Pesticide
		var regD, revD sql.NullTime
		var hazardClass, safetyInst sql.NullString
		err := rows.Scan(&p.RegistrationNumber, &p.CommercialName, &p.ActiveSubstances, &regD, &revD, &p.SafetyIntervalDays, &hazardClass, &safetyInst, &p.LastUpdated)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if regD.Valid {
			p.RegistrationDate = regD.Time.Format("2006-01-02")
		}
		if revD.Valid {
			p.RevocationDate = revD.Time.Format("2006-01-02")
		}
		p.HazardClassification = hazardClass.String
		p.SafetyInstructions = safetyInst.String
		list = append(list, p)
	}
	writeJSON(w, http.StatusOK, list)
}

// Pesticides Count Handler
func HandlePesticidesCount(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}
	var count int
	err := database.DB.QueryRow("SELECT COUNT(*) FROM pesticides").Scan(&count)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"count": count})
}

// Barcode Scan Endpoint - Looks up pesticide details from barcode
func HandleBarcodeScan(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	barcode := r.URL.Query().Get("barcode")
	if barcode == "" {
		writeError(w, http.StatusBadRequest, "Missing barcode parameter")
		return
	}

	var p models.Pesticide
	var regD, revD sql.NullTime
	var hazardClass, safetyInst sql.NullString
	
	err := db.QueryRow(`
		SELECT p.registration_number, p.commercial_name, p.active_substances, p.registration_date, p.revocation_date, 
		       p.safety_interval_days, p.hazard_classification, p.safety_instructions, p.last_updated 
		FROM pesticides p
		JOIN barcode_mappings m ON p.registration_number = m.registration_number
		WHERE m.barcode = $1
	`, barcode).Scan(&p.RegistrationNumber, &p.CommercialName, &p.ActiveSubstances, &regD, &revD, &p.SafetyIntervalDays, &hazardClass, &safetyInst, &p.LastUpdated)

	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "Barcode mapping not found. Please bind it to a pesticide first."})
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if regD.Valid {
		p.RegistrationDate = regD.Time.Format("2006-01-02")
	}
	if revD.Valid {
		p.RevocationDate = revD.Time.Format("2006-01-02")
	}
	p.HazardClassification = hazardClass.String
	p.SafetyInstructions = safetyInst.String

	writeJSON(w, http.StatusOK, p)
}

// Barcode Mapping Endpoint - Maps barcode to a pesticide registration number - RBAC Protected
func HandleBarcodeMap(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Must be admin, owner, or operator
	authUser, ok := GetUserFromContext(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Unauthorized: missing token")
		return
	}
	if authUser.Role != "admin" && authUser.Role != "owner" && authUser.Role != "operator" {
		writeError(w, http.StatusForbidden, "Forbidden: insufficient role privilege to map barcodes")
		return
	}

	var m models.BarcodeMapping
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if m.Barcode == "" || m.RegistrationNumber <= 0 {
		writeError(w, http.StatusBadRequest, "Missing barcode or registration_number fields")
		return
	}

	_, err := db.Exec(`
		INSERT INTO barcode_mappings (barcode, registration_number)
		VALUES ($1, $2)
		ON CONFLICT (barcode) DO UPDATE SET registration_number = EXCLUDED.registration_number
	`, m.Barcode, m.RegistrationNumber)

	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "Barcode mapped successfully"})
}

// HandleBarcodeImport handles POST /api/v1/barcode/import
func HandleBarcodeImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	authUser, ok := GetUserFromContext(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	if authUser.Role != "admin" && authUser.Role != "owner" {
		writeError(w, http.StatusForbidden, "Forbidden: Only admins and owners can import barcodes")
		return
	}

	// Parse multipart form (up to 5MB files) with max reader to prevent memory exhaustion
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
	err := r.ParseMultipartForm(5 << 20) // #nosec G120 - bounded by http.MaxBytesReader above
	if err != nil {
		writeError(w, http.StatusBadRequest, "Failed to parse multipart form")
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "Missing 'file' field in multipart form")
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("Failed to read CSV file: %v", err))
		return
	}

	if len(records) < 2 {
		writeError(w, http.StatusBadRequest, "CSV file is empty or missing headers")
		return
	}

	headers := records[0]
	barcodeIdx := -1
	regNumIdx := -1

	for i, h := range headers {
		hClean := strings.TrimSpace(strings.ToLower(h))
		if hClean == "barcode" || hClean == "codice_a_barre" || hClean == "ean" || hClean == "ean13" {
			barcodeIdx = i
		} else if hClean == "registration_number" || hClean == "numero_registrazione" || hClean == "codice_ministeriale" {
			regNumIdx = i
		}
	}

	if barcodeIdx == -1 || regNumIdx == -1 {
		writeError(w, http.StatusBadRequest, "CSV must contain at least 'barcode' and 'registration_number' columns")
		return
	}

	db := database.DB
	tx, err := db.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO barcode_mappings (barcode, registration_number)
		VALUES ($1, $2)
		ON CONFLICT (barcode) DO UPDATE SET registration_number = EXCLUDED.registration_number
	`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer stmt.Close()

	importedCount := 0
	for _, row := range records[1:] {
		if len(row) <= barcodeIdx || len(row) <= regNumIdx {
			continue
		}
		barcode := strings.TrimSpace(row[barcodeIdx])
		regNumStr := strings.TrimSpace(row[regNumIdx])

		if barcode == "" || regNumStr == "" {
			continue
		}

		regNumInt, err := strconv.Atoi(regNumStr)
		if err != nil {
			continue // skip row if registration number is not a valid integer
		}

		// Verify if the pesticide exists in the database
		var exists bool
		err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM pesticides WHERE registration_number = $1)", regNumInt).Scan(&exists)
		if err != nil || !exists {
			continue // skip mapping if the pesticide does not exist
		}

		_, err = stmt.Exec(barcode, regNumInt)
		if err != nil {
			writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to insert barcode %s: %v", barcode, err))
			return
		}
		importedCount++
	}

	err = tx.Commit()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to commit database transaction")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"count":   importedCount,
		"message": fmt.Sprintf("Imported %d barcode mappings successfully", importedCount),
	})
}

// HandleBarcodeList handles GET /api/v1/barcode/mappings
func HandleBarcodeList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	_, ok := GetUserFromContext(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	db := database.DB
	rows, err := db.Query(`
		SELECT m.barcode, m.registration_number, p.commercial_name
		FROM barcode_mappings m
		LEFT JOIN pesticides p ON m.registration_number = p.registration_number
		ORDER BY m.created_at DESC
	`)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	type Mapping struct {
		Barcode            string `json:"barcode"`
		RegistrationNumber int    `json:"registration_number"`
		CommercialName     string `json:"commercial_name"`
	}

	mappings := []Mapping{}
	for rows.Next() {
		var m Mapping
		var commName sql.NullString
		err := rows.Scan(&m.Barcode, &m.RegistrationNumber, &commName)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if commName.Valid {
			m.CommercialName = commName.String
		} else {
			m.CommercialName = fmt.Sprintf("Reg. %d", m.RegistrationNumber)
		}
		mappings = append(mappings, m)
	}

	writeJSON(w, http.StatusOK, mappings)
}

// HandleBarcodeDelete handles DELETE /api/v1/barcode/mappings/{barcode}
func HandleBarcodeDelete(w http.ResponseWriter, r *http.Request) {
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
		writeError(w, http.StatusForbidden, "Forbidden: Only admins and owners can delete barcode mappings")
		return
	}

	// Extract barcode from path
	path := r.URL.Path
	parts := strings.Split(path, "/")
	if len(parts) < 6 || parts[3] != "barcode" || parts[4] != "mappings" {
		writeError(w, http.StatusBadRequest, "Invalid URI format")
		return
	}
	barcode := parts[5]

	db := database.DB
	_, err := db.Exec("DELETE FROM barcode_mappings WHERE barcode = $1", barcode)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"success"}`))
}



// Purchases Handler (GET & POST) - RBAC Protected
func HandlePurchases(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	switch r.Method {
	case http.MethodGet:
		farmID := r.URL.Query().Get("farm_id")
		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator", "read_only"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		var rows *sql.Rows
		if farmID != "" {
			rows, err = db.Query("SELECT id, farm_id, purchase_date, registration_number, purchased_quantity, invoice_number, invoice_attachment_path, status, expiration_date, discharge_date, created_at FROM purchases WHERE farm_id = $1", farmID)
		} else {
			rows, err = db.Query("SELECT id, farm_id, purchase_date, registration_number, purchased_quantity, invoice_number, invoice_attachment_path, status, expiration_date, discharge_date, created_at FROM purchases")
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		purchases := []models.Purchase{}
		for rows.Next() {
			var p models.Purchase
			var pDate time.Time
			var attachment sql.NullString
			var expDate sql.NullTime
			var discDate sql.NullTime
			err := rows.Scan(&p.ID, &p.FarmID, &pDate, &p.RegistrationNumber, &p.PurchasedQuantity, &p.InvoiceNumber, &attachment, &p.Status, &expDate, &discDate, &p.CreatedAt)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			p.PurchaseDate = pDate.Format("2006-01-02")
			p.InvoiceAttachment = attachment.String
			if expDate.Valid {
				p.ExpirationDate = expDate.Time.Format("2006-01-02")
			}
			if discDate.Valid {
				p.DischargeDate = discDate.Time.Format("2006-01-02")
			}
			purchases = append(purchases, p)
		}
		writeJSON(w, http.StatusOK, purchases)

	case http.MethodPost:
		var p models.Purchase
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		if p.FarmID == "" || p.PurchaseDate == "" || p.RegistrationNumber <= 0 || p.PurchasedQuantity <= 0 {
			writeError(w, http.StatusBadRequest, "Missing mandatory purchase fields")
			return
		}

		var farmType string
		_ = db.QueryRow("SELECT COALESCE(farm_type, 'professional') FROM farms WHERE id = $1", p.FarmID).Scan(&farmType)
		if farmType != "hobbyist" && strings.TrimSpace(p.InvoiceNumber) == "" {
			writeError(w, http.StatusBadRequest, "Missing mandatory invoice_number field")
			return
		}

		// Owner, operator, and admin can add purchases
		_, err := checkFarmAccess(r, p.FarmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		pDate, err := time.Parse("2006-01-02", p.PurchaseDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid purchase date format (must be YYYY-MM-DD)")
			return
		}

		if p.Status == "" {
			p.Status = "in_stock"
		}

		var expDate sql.NullTime
		if p.ExpirationDate != "" {
			parsedExp, err := time.Parse("2006-01-02", p.ExpirationDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid expiration date format (must be YYYY-MM-DD)")
				return
			}
			expDate.Time = parsedExp
			expDate.Valid = true
		} else {
			expDate.Time = pDate.AddDate(2, 0, 0)
			expDate.Valid = true
		}

		var discDate sql.NullTime
		if p.DischargeDate != "" {
			parsedDisc, err := time.Parse("2006-01-02", p.DischargeDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid discharge date format (must be YYYY-MM-DD)")
				return
			}
			discDate.Time = parsedDisc
			discDate.Valid = true
		}

		err = db.QueryRow(`
			INSERT INTO purchases (farm_id, purchase_date, registration_number, purchased_quantity, invoice_number, invoice_attachment_path, status, expiration_date, discharge_date)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			RETURNING id, status, expiration_date, discharge_date, created_at
		`, p.FarmID, pDate, p.RegistrationNumber, p.PurchasedQuantity, p.InvoiceNumber, p.InvoiceAttachment, p.Status, expDate, discDate).Scan(&p.ID, &p.Status, &expDate, &discDate, &p.CreatedAt)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if expDate.Valid {
			p.ExpirationDate = expDate.Time.Format("2006-01-02")
		}
		if discDate.Valid {
			p.DischargeDate = discDate.Time.Format("2006-01-02")
		}
		writeJSON(w, http.StatusCreated, p)

	case http.MethodPut:
		var p models.Purchase
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		if p.ID == "" || p.FarmID == "" || p.PurchaseDate == "" || p.RegistrationNumber <= 0 || p.PurchasedQuantity <= 0 {
			writeError(w, http.StatusBadRequest, "Missing mandatory purchase fields")
			return
		}

		var farmType string
		_ = db.QueryRow("SELECT COALESCE(farm_type, 'professional') FROM farms WHERE id = $1", p.FarmID).Scan(&farmType)
		if farmType != "hobbyist" && strings.TrimSpace(p.InvoiceNumber) == "" {
			writeError(w, http.StatusBadRequest, "Missing mandatory invoice_number field")
			return
		}

		// Owner, operator, and admin can edit purchases
		_, err := checkFarmAccess(r, p.FarmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		pDate, err := time.Parse("2006-01-02", p.PurchaseDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid purchase date format (must be YYYY-MM-DD)")
			return
		}

		if p.Status == "" {
			p.Status = "in_stock"
		}

		var expDate sql.NullTime
		if p.ExpirationDate != "" {
			parsedExp, err := time.Parse("2006-01-02", p.ExpirationDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid expiration date format (must be YYYY-MM-DD)")
				return
			}
			expDate.Time = parsedExp
			expDate.Valid = true
		}

		var discDate sql.NullTime
		if p.DischargeDate != "" {
			parsedDisc, err := time.Parse("2006-01-02", p.DischargeDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid discharge date format (must be YYYY-MM-DD)")
				return
			}
			discDate.Time = parsedDisc
			discDate.Valid = true
		}

		_, err = db.Exec(`
			UPDATE purchases 
			SET farm_id = $1, purchase_date = $2, registration_number = $3, purchased_quantity = $4, invoice_number = $5, invoice_attachment_path = $6, status = $7, expiration_date = $8, discharge_date = $9
			WHERE id = $10
		`, p.FarmID, pDate, p.RegistrationNumber, p.PurchasedQuantity, p.InvoiceNumber, p.InvoiceAttachment, p.Status, expDate, discDate, p.ID)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, p)

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		farmID := r.URL.Query().Get("farm_id")
		if id == "" || farmID == "" {
			writeError(w, http.StatusBadRequest, "Missing id or farm_id parameter")
			return
		}

		// Owner, operator, and admin can delete purchases
		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		_, err = db.Exec("DELETE FROM purchases WHERE id = $1 AND farm_id = $2", id, farmID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func formatStartTime(raw string) string {
	if raw == "" {
		return ""
	}
	// Se contiene 'T', es. "0000-01-01T11:11:00Z"
	if strings.Contains(raw, "T") {
		parts := strings.Split(raw, "T")
		if len(parts) > 1 {
			timePart := parts[1]
			if len(timePart) >= 5 {
				return timePart[:5] // estrae "11:11"
			}
			return timePart
		}
	}
	// Se contiene ':', es. "11:11:00"
	if strings.Contains(raw, ":") {
		parts := strings.Split(raw, ":")
		if len(parts) >= 2 {
			// Puliamo spazi e formattiamo a 2 cifre
			h := strings.TrimSpace(parts[0])
			m := strings.TrimSpace(parts[1])
			if len(h) == 1 {
				h = "0" + h
			}
			if len(m) == 1 {
				m = "0" + m
			}
			return h + ":" + m
		}
	}
	return raw
}

// Treatments Handler (GET & POST) with business/legal compliance validations
func HandleTreatments(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	switch r.Method {
	case http.MethodGet:
		farmID := r.URL.Query().Get("farm_id")
		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator", "read_only"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}
		var rows *sql.Rows
		
		query := `
			SELECT t.id, t.farm_id, t.plot_id, t.operator_id, t.sprayer_id, t.tractor_id, t.treatment_date, t.start_time, 
			       t.registration_number, t.total_quantity_used, t.dosage_per_hectare, t.target_pest, 
			       t.eppo_crop_code, t.bbch_stage, t.is_contractor, t.contractor_name, 
			       t.contractor_attachment_path, t.notes, t.created_at,
			       p.safety_interval_days,
			       o.license_expiration_date,
			       pl.possession_type, pl.contract_start_date, pl.contract_end_date
			FROM treatments t
			JOIN pesticides p ON t.registration_number = p.registration_number
			JOIN operators o ON t.operator_id = o.id
			JOIN plots pl ON t.plot_id = pl.id
		`
		
		if farmID != "" {
			rows, err = db.Query(query+" WHERE t.farm_id = $1 ORDER BY t.treatment_date DESC", farmID)
		} else {
			rows, err = db.Query(query + " ORDER BY t.treatment_date DESC")
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		treatments := []models.Treatment{}
		for rows.Next() {
			var t models.Treatment
			var treatDate time.Time
			var sprayerID sql.NullString
			var tractorID sql.NullString
			var startTime sql.NullString
			var bbch sql.NullString
			var contrName sql.NullString
			var contrPath sql.NullString
			var notes sql.NullString
			var safetyIntervalDays int
			var licenseExpDate sql.NullTime
			var possessionNull sql.NullString
			var contractStartNull sql.NullTime
			var contractEndNull sql.NullTime

			err := rows.Scan(
				&t.ID, &t.FarmID, &t.PlotID, &t.OperatorID, &sprayerID, &tractorID, &treatDate, &startTime,
				&t.RegistrationNumber, &t.TotalQuantityUsed, &t.DosagePerHectare, &t.TargetPest,
				&t.EppoCropCode, &bbch, &t.IsContractor, &contrName, &contrPath, &notes, &t.CreatedAt,
				&safetyIntervalDays, &licenseExpDate, &possessionNull, &contractStartNull, &contractEndNull,
			)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}

			t.TreatmentDate = treatDate.Format("2006-01-02")
			t.SprayerID = sprayerID.String
			t.TractorID = tractorID.String
			t.StartTime = formatStartTime(startTime.String)
			t.BbchStage = bbch.String
			t.ContractorName = contrName.String
			t.ContractorAttachmentPath = contrPath.String
			t.Notes = notes.String

			// Apply compliance flags on retrieval
			// 1. License expired check
			if licenseExpDate.Valid && treatDate.After(licenseExpDate.Time) {
				t.AlertLicenseExpired = true
			}

			// 2. Possession lease validity check
			if possessionNull.Valid && (possessionNull.String == "Affitto" || possessionNull.String == "Comodato") {
				if contractStartNull.Valid && treatDate.Before(contractStartNull.Time) {
					t.AlertInvalidPossession = true
				}
				if contractEndNull.Valid && treatDate.After(contractEndNull.Time) {
					t.AlertInvalidPossession = true
				}
			}

			// 3. Late recording check (>30 days delay between treatment date and registration/current date)
			now := time.Now()
			diff := now.Sub(treatDate)
			if diff.Hours() > 24*30 {
				t.AlertLateRecording = true
			}

			// Calculate safe harvest date
			safeHarvest := treatDate.AddDate(0, 0, safetyIntervalDays)
			t.SafeHarvestDate = safeHarvest.Format("2006-01-02")

			treatments = append(treatments, t)
		}
		writeJSON(w, http.StatusOK, treatments)

	case http.MethodPost:
		var t models.Treatment
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		// Owner, operator, and admin can post treatments
		_, err := checkFarmAccess(r, t.FarmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		// Validation of inputs
		if t.FarmID == "" || t.PlotID == "" || t.OperatorID == "" || t.TreatmentDate == "" || t.RegistrationNumber <= 0 || t.TotalQuantityUsed <= 0 || t.DosagePerHectare <= 0 || t.TargetPest == "" || t.EppoCropCode == "" {
			writeError(w, http.StatusBadRequest, "Missing or invalid mandatory treatment fields")
			return
		}

		treatDate, err := time.Parse("2006-01-02", t.TreatmentDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid treatment date format (must be YYYY-MM-DD)")
			return
		}

		// --- COMPLIANCE VALIDATIONS ---

		// 1. Check if pesticide is revoked/banned and fetch safety_interval_days in a single query
		var revocationDate sql.NullTime
		var safetyIntervalDays int
		err = db.QueryRow("SELECT revocation_date, safety_interval_days FROM pesticides WHERE registration_number = $1", t.RegistrationNumber).Scan(&revocationDate, &safetyIntervalDays)
		if err == sql.ErrNoRows {
			writeError(w, http.StatusBadRequest, "Pesticide not found in reference database")
			return
		} else if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		if revocationDate.Valid && treatDate.After(revocationDate.Time) {
			writeError(w, http.StatusForbidden, fmt.Sprintf("CRITICAL COMPLIANCE VIOLATION: The selected pesticide was revoked on %s and cannot be used for a treatment on %s.", 
				revocationDate.Time.Format("2006-01-02"), t.TreatmentDate))
			return
		}

		// 2. Check if operator's application license (patentino) was valid on treatment date
		var licenseExpirationDate sql.NullTime
		var operatorName string
		var noLicensePfnpo bool
		err = db.QueryRow("SELECT name, license_expiration_date, COALESCE(no_license_pfnpo, FALSE) FROM operators WHERE id = $1", t.OperatorID).Scan(&operatorName, &licenseExpirationDate, &noLicensePfnpo)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Operator not found")
			return
		}

		if !noLicensePfnpo && licenseExpirationDate.Valid && treatDate.After(licenseExpirationDate.Time) {
			writeError(w, http.StatusForbidden, fmt.Sprintf("CRITICAL COMPLIANCE VIOLATION: Operator %s's license (patentino) expired on %s. Cannot log treatment on %s.", 
				operatorName, licenseExpirationDate.Time.Format("2006-01-02"), t.TreatmentDate))
			return
		}

		// 2b. Check if the plot has a valid possession/lease contract at the time of treatment
		var possessionType sql.NullString
		var contractStart sql.NullTime
		var contractEnd sql.NullTime
		var plotName string
		err = db.QueryRow("SELECT name, possession_type, contract_start_date, contract_end_date FROM plots WHERE id = $1", t.PlotID).Scan(&plotName, &possessionType, &contractStart, &contractEnd)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Plot not found")
			return
		}

		if possessionType.Valid && (possessionType.String == "Affitto" || possessionType.String == "Comodato") {
			if contractStart.Valid && treatDate.Before(contractStart.Time) {
				writeError(w, http.StatusForbidden, fmt.Sprintf("CRITICAL COMPLIANCE VIOLATION: The lease contract for plot %s starts on %s. Cannot log treatment on %s.",
					plotName, contractStart.Time.Format("2006-01-02"), t.TreatmentDate))
				return
			}
			if contractEnd.Valid && treatDate.After(contractEnd.Time) {
				writeError(w, http.StatusForbidden, fmt.Sprintf("CRITICAL COMPLIANCE VIOLATION: The lease contract for plot %s expired on %s. Cannot log treatment on %s.",
					plotName, contractEnd.Time.Format("2006-01-02"), t.TreatmentDate))
				return
			}
		}

		// 3. Late recording warning (log treatment date vs current date)
		now := time.Now()
		diff := now.Sub(treatDate)
		if diff.Hours() > 24*30 {
			t.AlertLateRecording = true
			log.Printf("Warning: Treatment recorded late. Delay: %.1f days (> 30 days limit)", diff.Hours()/24)
		}

		// Save the treatment record to database
		var sID interface{} = nil
		if t.SprayerID != "" {
			sID = t.SprayerID
		}
		var trID interface{} = nil
		if t.TractorID != "" {
			trID = t.TractorID
		}
		var sTime interface{} = nil
		if t.StartTime != "" {
			sTime = t.StartTime
		}

		err = db.QueryRow(`
			INSERT INTO treatments (
				farm_id, plot_id, operator_id, sprayer_id, tractor_id, treatment_date, start_time, 
				registration_number, total_quantity_used, dosage_per_hectare, target_pest, 
				eppo_crop_code, bbch_stage, is_contractor, contractor_name, contractor_attachment_path, notes
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
			RETURNING id, created_at
		`, t.FarmID, t.PlotID, t.OperatorID, sID, trID, treatDate, sTime,
			t.RegistrationNumber, t.TotalQuantityUsed, t.DosagePerHectare, t.TargetPest,
			t.EppoCropCode, t.BbchStage, t.IsContractor, t.ContractorName, t.ContractorAttachmentPath, t.Notes).Scan(&t.ID, &t.CreatedAt)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		t.SafeHarvestDate = treatDate.AddDate(0, 0, safetyIntervalDays).Format("2006-01-02")
		
		writeJSON(w, http.StatusCreated, t)

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// Machine-readable electronic export (JSON) of the Treatment Register (Campania Journal) for a Farm
func HandleRegisterExport(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	farmID := r.URL.Query().Get("farm_id")
	if farmID == "" {
		writeError(w, http.StatusBadRequest, "Missing farm_id parameter")
		return
	}

	// Verify farm access
	_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator", "read_only"})
	if err != nil {
		if strings.Contains(err.Error(), "unauthorized") {
			writeError(w, http.StatusUnauthorized, err.Error())
		} else {
			writeError(w, http.StatusForbidden, err.Error())
		}
		return
	}

	// 1. Fetch Farm details
	var farm models.Farm
	err = db.QueryRow(`
		SELECT id, company_name, COALESCE(vat_number, ''), COALESCE(tax_code, ''), COALESCE(owner_name, ''), COALESCE(address, ''), COALESCE(municipality, ''), COALESCE(postal_code, ''), COALESCE(province, ''), created_at 
		FROM farms WHERE id = $1
	`, farmID).Scan(&farm.ID, &farm.CompanyName, &farm.VatNumber, &farm.TaxCode, &farm.OwnerName, &farm.Address, &farm.Municipality, &farm.PostalCode, &farm.Province, &farm.CreatedAt)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Farm not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// 2. Fetch all treatments of this farm with associated references
	type ExportedTreatment struct {
		TreatmentID        string    `json:"treatment_id"`
		TreatmentDate      string    `json:"treatment_date"`
		StartTime          string    `json:"start_time,omitempty"`
		PlotName           string    `json:"plot_name"`
		PlotCadastralSheet string    `json:"plot_cadastral_sheet"`
		PlotCadastralParcel string   `json:"plot_cadastral_parcel"`
		PlotGsaaCode       string    `json:"plot_gsaa_code,omitempty"`
		PlotAreaHectares   float64   `json:"plot_area_hectares"`
		OperatorName       string    `json:"operator_name"`
		OperatorLicense    string    `json:"operator_license"`
		SprayerBrandModel  string    `json:"sprayer_brand_model,omitempty"`
		TractorBrandModel  string    `json:"tractor_brand_model,omitempty"`
		PesticideName      string    `json:"pesticide_name"`
		PesticideRegNum    int       `json:"pesticide_registration_number"`
		ActiveSubstances   string    `json:"active_substances"`
		TotalQuantityUsed  float64   `json:"total_quantity_used"`
		DosagePerHectare   float64   `json:"dosage_per_hectare"`
		TargetPest         string    `json:"target_pest"`
		EppoCropCode       string    `json:"eppo_crop_code"`
		BbchStage          string    `json:"bbch_stage,omitempty"`
		IsContractor       bool      `json:"is_contractor"`
		ContractorName     string    `json:"contractor_name,omitempty"`
		Notes              string    `json:"notes,omitempty"`
		SafeHarvestDate    string    `json:"safe_harvest_date"`
		AlertLateRecording bool      `json:"alert_late_recording"`
		LoggedAt           time.Time `json:"logged_at"`
	}

	query := `
		SELECT 
			t.id, t.treatment_date, t.start_time, 
			p_lot.name || COALESCE(
				(SELECT ' (' || split_part(crop_name, ' (', 1) || ')' FROM plot_crops WHERE plot_id = t.plot_id AND crop_eppo_code = t.eppo_crop_code AND status = 'active' LIMIT 1),
				(SELECT ' (' || split_part(crop_name, ' (', 1) || ')' FROM plot_crops WHERE plot_id = t.plot_id AND crop_eppo_code = t.eppo_crop_code LIMIT 1),
				''
			) AS plot_name,
			COALESCE(p_lot.cadastral_sheet, ''), COALESCE(p_lot.cadastral_parcel, ''), p_lot.gsaa_code,
			COALESCE(
				(SELECT area_hectares FROM plot_crops WHERE plot_id = t.plot_id AND crop_eppo_code = t.eppo_crop_code AND status = 'active' LIMIT 1),
				(SELECT area_hectares FROM plot_crops WHERE plot_id = t.plot_id AND crop_eppo_code = t.eppo_crop_code LIMIT 1),
				p_lot.area_hectares
			) AS area_hectares,
			o.name, COALESCE(o.license_number, ''),
			s.brand, s.model,
			tr.brand, tr.model,
			pest.commercial_name, pest.registration_number, pest.active_substances, pest.safety_interval_days,
			t.total_quantity_used, t.dosage_per_hectare, t.target_pest, t.eppo_crop_code, t.bbch_stage,
			t.is_contractor, t.contractor_name, t.notes, t.created_at
		FROM treatments t
		JOIN plots p_lot ON t.plot_id = p_lot.id
		JOIN operators o ON t.operator_id = o.id
		LEFT JOIN sprayers s ON t.sprayer_id = s.id
		LEFT JOIN tractors tr ON t.tractor_id = tr.id
		JOIN pesticides pest ON t.registration_number = pest.registration_number
		WHERE t.farm_id = $1
	`
	args := []interface{}{farmID}
	placeholderIdx := 2

	startDate := r.URL.Query().Get("start_date")
	if startDate != "" {
		if _, err := time.Parse("2006-01-02", startDate); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid start_date format, must be YYYY-MM-DD")
			return
		}
		query += fmt.Sprintf(" AND t.treatment_date >= $%d", placeholderIdx) // #nosec G202 - placeholderIdx is an integer index, parameter is passed via args
		args = append(args, startDate)
		placeholderIdx++
	}

	endDate := r.URL.Query().Get("end_date")
	if endDate != "" {
		if _, err := time.Parse("2006-01-02", endDate); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid end_date format, must be YYYY-MM-DD")
			return
		}
		query += fmt.Sprintf(" AND t.treatment_date <= $%d", placeholderIdx) // #nosec G202 - placeholderIdx is an integer index, parameter is passed via args
		args = append(args, endDate)
		placeholderIdx++
	}

	query += " ORDER BY t.treatment_date ASC"

	rows, err := db.Query(query, args...)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	exportedTreatments := []ExportedTreatment{}
	for rows.Next() {
		var et ExportedTreatment
		var treatDate time.Time
		var sTime sql.NullString
		var gsaa sql.NullString
		var sBrand, sModel sql.NullString
		var trBrand, trModel sql.NullString
		var bbch sql.NullString
		var contrName sql.NullString
		var notes sql.NullString
		var safetyIntervalDays int

		err := rows.Scan(
			&et.TreatmentID, &treatDate, &sTime,
			&et.PlotName, &et.PlotCadastralSheet, &et.PlotCadastralParcel, &gsaa, &et.PlotAreaHectares,
			&et.OperatorName, &et.OperatorLicense,
			&sBrand, &sModel,
			&trBrand, &trModel,
			&et.PesticideName, &et.PesticideRegNum, &et.ActiveSubstances, &safetyIntervalDays,
			&et.TotalQuantityUsed, &et.DosagePerHectare, &et.TargetPest, &et.EppoCropCode, &bbch,
			&et.IsContractor, &contrName, &notes, &et.LoggedAt,
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		et.TreatmentDate = treatDate.Format("2006-01-02")
		et.StartTime = formatStartTime(sTime.String)
		et.PlotGsaaCode = gsaa.String
		et.BbchStage = bbch.String
		et.ContractorName = contrName.String
		et.Notes = notes.String

		if sBrand.Valid && sModel.Valid {
			et.SprayerBrandModel = sBrand.String + " " + sModel.String
		}
		if trBrand.Valid && trModel.Valid {
			et.TractorBrandModel = trBrand.String + " " + trModel.String
		}

		// Apply compliance logic
		now := time.Now()
		if now.Sub(treatDate).Hours() > 24*30 {
			et.AlertLateRecording = true
		}
		et.SafeHarvestDate = treatDate.AddDate(0, 0, safetyIntervalDays).Format("2006-01-02")

		exportedTreatments = append(exportedTreatments, et)
	}

	// 3. Construct Export Payload
	exportPayload := map[string]interface{}{
		"export_date":    time.Now().Format(time.RFC3339),
		"regulation":     "EU 2023/564 & D.Lgs. 150/2012",
		"farm_details":   farm,
		"treatments_log": exportedTreatments,
	}

	// Set headers for file download
	fileName := fmt.Sprintf("AgriReg_RegisterExport_%s_%s.json", farm.VatNumber, time.Now().Format("20060102"))
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", fileName))
	
	writeJSON(w, http.StatusOK, exportPayload)
}

// HandleTreatmentByID handles PUT and DELETE requests for a specific treatment by ID.
func HandleTreatmentByID(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	
	// Go 1.22 ServeMux allows r.PathValue("id")
	treatmentID := r.PathValue("id")
	if treatmentID == "" {
		// Fallback for manual parsing
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) >= 5 {
			treatmentID = parts[4]
		}
	}
	if treatmentID == "" {
		writeError(w, http.StatusBadRequest, "Missing treatment ID")
		return
	}

	// 1. Retrieve the existing treatment to verify ownership and existence
	var existingFarmID string
	err := db.QueryRow("SELECT farm_id FROM treatments WHERE id = $1", treatmentID).Scan(&existingFarmID)
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "Treatment not found")
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// 2. Perform RBAC validation: Requester must be admin, owner, or operator mapped to this farm
	_, err = checkFarmAccess(r, existingFarmID, []string{"admin", "owner", "operator"})
	if err != nil {
		if strings.Contains(err.Error(), "unauthorized") {
			writeError(w, http.StatusUnauthorized, err.Error())
		} else {
			writeError(w, http.StatusForbidden, err.Error())
		}
		return
	}

	switch r.Method {
	case http.MethodPut:
		// --- PUT: Update Treatment ---
		var t models.Treatment
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		// Ensure we don't change the farm_id to one we don't own
		if t.FarmID == "" {
			t.FarmID = existingFarmID
		}
		if t.FarmID != existingFarmID {
			// Check access to the new farm_id as well
			_, err = checkFarmAccess(r, t.FarmID, []string{"admin", "owner", "operator"})
			if err != nil {
				writeError(w, http.StatusForbidden, "Forbidden: Cannot move treatment to a farm you don't manage")
				return
			}
		}

		// Input validation
		if t.PlotID == "" || t.OperatorID == "" || t.TreatmentDate == "" || t.RegistrationNumber <= 0 || t.TotalQuantityUsed <= 0 || t.DosagePerHectare <= 0 || t.TargetPest == "" || t.EppoCropCode == "" {
			writeError(w, http.StatusBadRequest, "Missing or invalid mandatory treatment fields")
			return
		}

		treatDate, err := time.Parse("2006-01-02", t.TreatmentDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid treatment date format (must be YYYY-MM-DD)")
			return
		}

		// --- COMPLIANCE VALIDATIONS ---

		// 1. Check if pesticide is revoked/banned and fetch safety_interval_days in a single query
		var revocationDate sql.NullTime
		var safetyIntervalDays int
		err = db.QueryRow("SELECT revocation_date, safety_interval_days FROM pesticides WHERE registration_number = $1", t.RegistrationNumber).Scan(&revocationDate, &safetyIntervalDays)
		if err == sql.ErrNoRows {
			writeError(w, http.StatusBadRequest, "Pesticide not found in reference database")
			return
		} else if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		if revocationDate.Valid && treatDate.After(revocationDate.Time) {
			writeError(w, http.StatusForbidden, fmt.Sprintf("CRITICAL COMPLIANCE VIOLATION: The selected pesticide was revoked on %s and cannot be used for a treatment on %s.", 
				revocationDate.Time.Format("2006-01-02"), t.TreatmentDate))
			return
		}

		// 2. Check if operator's license was valid on treatment date
		var licenseExpirationDate sql.NullTime
		var operatorName string
		var noLicensePfnpo bool
		err = db.QueryRow("SELECT name, license_expiration_date, COALESCE(no_license_pfnpo, FALSE) FROM operators WHERE id = $1", t.OperatorID).Scan(&operatorName, &licenseExpirationDate, &noLicensePfnpo)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Operator not found")
			return
		}

		if !noLicensePfnpo && licenseExpirationDate.Valid && treatDate.After(licenseExpirationDate.Time) {
			writeError(w, http.StatusForbidden, fmt.Sprintf("CRITICAL COMPLIANCE VIOLATION: Operator %s's license (patentino) expired on %s. Cannot log treatment on %s.", 
				operatorName, licenseExpirationDate.Time.Format("2006-01-02"), t.TreatmentDate))
			return
		}

		// 2b. Check if the plot has a valid possession/lease contract at the time of treatment
		var possessionType sql.NullString
		var contractStart sql.NullTime
		var contractEnd sql.NullTime
		var plotName string
		err = db.QueryRow("SELECT name, possession_type, contract_start_date, contract_end_date FROM plots WHERE id = $1", t.PlotID).Scan(&plotName, &possessionType, &contractStart, &contractEnd)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Plot not found")
			return
		}

		if possessionType.Valid && (possessionType.String == "Affitto" || possessionType.String == "Comodato") {
			if contractStart.Valid && treatDate.Before(contractStart.Time) {
				writeError(w, http.StatusForbidden, fmt.Sprintf("CRITICAL COMPLIANCE VIOLATION: The lease contract for plot %s starts on %s. Cannot log treatment on %s.",
					plotName, contractStart.Time.Format("2006-01-02"), t.TreatmentDate))
				return
			}
			if contractEnd.Valid && treatDate.After(contractEnd.Time) {
				writeError(w, http.StatusForbidden, fmt.Sprintf("CRITICAL COMPLIANCE VIOLATION: The lease contract for plot %s expired on %s. Cannot log treatment on %s.",
					plotName, contractEnd.Time.Format("2006-01-02"), t.TreatmentDate))
				return
			}
		}

		// 3. Late recording warning
		now := time.Now()
		diff := now.Sub(treatDate)
		if diff.Hours() > 24*30 {
			t.AlertLateRecording = true
		}

		// Execute database update
		var sID interface{} = nil
		if t.SprayerID != "" {
			sID = t.SprayerID
		}
		var trID interface{} = nil
		if t.TractorID != "" {
			trID = t.TractorID
		}
		var sTime interface{} = nil
		if t.StartTime != "" {
			sTime = t.StartTime
		}

		_, err = db.Exec(`
			UPDATE treatments SET
				farm_id = $1, plot_id = $2, operator_id = $3, sprayer_id = $4, tractor_id = $5, treatment_date = $6, start_time = $7, 
				registration_number = $8, total_quantity_used = $9, dosage_per_hectare = $10, target_pest = $11, 
				eppo_crop_code = $12, bbch_stage = $13, is_contractor = $14, contractor_name = $15, notes = $16
			WHERE id = $17
		`, t.FarmID, t.PlotID, t.OperatorID, sID, trID, treatDate, sTime, t.RegistrationNumber, 
			t.TotalQuantityUsed, t.DosagePerHectare, t.TargetPest, t.EppoCropCode, t.BbchStage, 
			t.IsContractor, t.ContractorName, t.Notes, treatmentID)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{"status": "success"})

	case http.MethodDelete:
		// --- DELETE: Delete Treatment ---
		_, err = db.Exec("DELETE FROM treatments WHERE id = $1", treatmentID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{"status": "success"})

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// HandleFarmByID handles PUT /api/v1/farms/{id}
func HandleFarmByID(w http.ResponseWriter, r *http.Request) {
	db := database.DB

	farmID := r.PathValue("id")
	if farmID == "" {
		parts := strings.Split(r.URL.Path, "/")
		if len(parts) >= 5 {
			farmID = parts[4]
		}
	}
	if farmID == "" {
		writeError(w, http.StatusBadRequest, "Missing farm ID")
		return
	}

	// Perform RBAC validation: Requester must be admin or owner mapped to this farm
	_, err := checkFarmAccess(r, farmID, []string{"admin", "owner"})
	if err != nil {
		if strings.Contains(err.Error(), "unauthorized") {
			writeError(w, http.StatusUnauthorized, err.Error())
		} else {
			writeError(w, http.StatusForbidden, err.Error())
		}
		return
	}

	switch r.Method {
	case http.MethodPut:
		var f models.Farm
		if err := json.NewDecoder(r.Body).Decode(&f); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		if f.FarmType != "hobbyist" {
			f.FarmType = "professional"
		}

		if f.CompanyName == "" || (f.FarmType != "hobbyist" && f.VatNumber == "") || f.OwnerName == "" || f.Municipality == "" || f.PostalCode == "" || f.Province == "" {
			writeError(w, http.StatusBadRequest, "Missing mandatory farm fields")
			return
		}

		var vatNumber *string
		trimmedVat := strings.TrimSpace(f.VatNumber)
		if trimmedVat != "" {
			vatNumber = &trimmedVat
		}

		var taxCode *string
		trimmedTaxCode := strings.TrimSpace(f.TaxCode)
		if trimmedTaxCode != "" {
			taxCode = &trimmedTaxCode
		}

		var address *string
		trimmedAddress := strings.TrimSpace(f.Address)
		if trimmedAddress != "" {
			address = &trimmedAddress
		}

		var sianLastSync *time.Time
		if f.SianLastSync != "" {
			t, err := time.Parse("2006-01-02 15:04:05", f.SianLastSync)
			if err == nil {
				sianLastSync = &t
			} else {
				t2, err2 := time.Parse(time.RFC3339, f.SianLastSync)
				if err2 == nil {
					sianLastSync = &t2
				}
			}
		}

		_, err = db.Exec(`
			UPDATE farms 
			SET company_name = $1, vat_number = $2, tax_code = $3, owner_name = $4, address = $5, municipality = $6, postal_code = $7, province = $8,
			    sian_status = $9, sian_last_sync = $10, pac_iban = $11, legal_representative = $12, rea_number = $13, farm_type = $14
			WHERE id = $15
		`, f.CompanyName, vatNumber, taxCode, f.OwnerName, address, f.Municipality, f.PostalCode, f.Province, f.SianStatus, sianLastSync, f.PacIban, f.LegalRepresentative, f.ReaNumber, f.FarmType, farmID)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Retrieve updated farm to return
		var updatedFarm models.Farm
		var vatNumberNull sql.NullString
		var taxCodeNull sql.NullString
		var addressNull sql.NullString
		var sianStatusNull sql.NullString
		var sianLastSyncNull sql.NullTime
		var pacIbanNull sql.NullString
		var legalRepNull sql.NullString
		var reaNumNull sql.NullString
		var farmTypeNull sql.NullString

		err = db.QueryRow(`
			SELECT id, company_name, vat_number, tax_code, owner_name, address, municipality, postal_code, province, created_at, sian_status, sian_last_sync, pac_iban, legal_representative, rea_number, farm_type 
			FROM farms 
			WHERE id = $1
		`, farmID).Scan(&updatedFarm.ID, &updatedFarm.CompanyName, &vatNumberNull, &taxCodeNull, &updatedFarm.OwnerName, &addressNull, &updatedFarm.Municipality, &updatedFarm.PostalCode, &updatedFarm.Province, &updatedFarm.CreatedAt,
			&sianStatusNull, &sianLastSyncNull, &pacIbanNull, &legalRepNull, &reaNumNull, &farmTypeNull)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		if vatNumberNull.Valid {
			updatedFarm.VatNumber = vatNumberNull.String
		}
		if taxCodeNull.Valid {
			updatedFarm.TaxCode = taxCodeNull.String
		}
		if addressNull.Valid {
			updatedFarm.Address = addressNull.String
		}
		if sianStatusNull.Valid {
			updatedFarm.SianStatus = sianStatusNull.String
		}
		if sianLastSyncNull.Valid {
			updatedFarm.SianLastSync = sianLastSyncNull.Time.Format("2006-01-02 15:04:05")
		}
		if pacIbanNull.Valid {
			updatedFarm.PacIban = pacIbanNull.String
		}
		if legalRepNull.Valid {
			updatedFarm.LegalRepresentative = legalRepNull.String
		}
		if reaNumNull.Valid {
			updatedFarm.ReaNumber = reaNumNull.String
		}
		updatedFarm.FarmType = farmTypeNull.String
		if updatedFarm.FarmType == "" {
			updatedFarm.FarmType = "professional"
		}

		writeJSON(w, http.StatusOK, updatedFarm)

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// WasteDisposals Handler - RBAC Protected
func HandleWasteDisposals(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	switch r.Method {
	case http.MethodGet:
		farmID := r.URL.Query().Get("farm_id")
		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator", "read_only"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		var rows *sql.Rows
		if farmID != "" {
			rows, err = db.Query("SELECT id, farm_id, disposal_date, cer_code, waste_description, quantity, unit_of_measure, fir_number, carrier_name, disposal_site, notes, created_at FROM waste_disposals WHERE farm_id = $1 ORDER BY disposal_date DESC", farmID)
		} else {
			rows, err = db.Query("SELECT id, farm_id, disposal_date, cer_code, waste_description, quantity, unit_of_measure, fir_number, carrier_name, disposal_site, notes, created_at FROM waste_disposals ORDER BY disposal_date DESC")
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		disposals := []models.WasteDisposal{}
		for rows.Next() {
			var wd models.WasteDisposal
			var dispDate time.Time
			var notes sql.NullString
			err := rows.Scan(&wd.ID, &wd.FarmID, &dispDate, &wd.CerCode, &wd.WasteDescription, &wd.Quantity, &wd.UnitOfMeasure, &wd.FirNumber, &wd.CarrierName, &wd.DisposalSite, &notes, &wd.CreatedAt)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			wd.DisposalDate = dispDate.Format("2006-01-02")
			wd.Notes = notes.String
			disposals = append(disposals, wd)
		}
		writeJSON(w, http.StatusOK, disposals)

	case http.MethodPost:
		var wd models.WasteDisposal
		if err := json.NewDecoder(r.Body).Decode(&wd); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		if wd.FarmID == "" || wd.DisposalDate == "" || wd.CerCode == "" || wd.WasteDescription == "" || wd.Quantity <= 0 || wd.FirNumber == "" || wd.CarrierName == "" || wd.DisposalSite == "" {
			writeError(w, http.StatusBadRequest, "Missing mandatory waste disposal fields")
			return
		}

		_, err := checkFarmAccess(r, wd.FarmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		dispDate, err := time.Parse("2006-01-02", wd.DisposalDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid disposal date format (must be YYYY-MM-DD)")
			return
		}

		err = db.QueryRow(`
			INSERT INTO waste_disposals (farm_id, disposal_date, cer_code, waste_description, quantity, unit_of_measure, fir_number, carrier_name, disposal_site, notes)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING id, created_at
		`, wd.FarmID, dispDate, wd.CerCode, wd.WasteDescription, wd.Quantity, wd.UnitOfMeasure, wd.FirNumber, wd.CarrierName, wd.DisposalSite, wd.Notes).Scan(&wd.ID, &wd.CreatedAt)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, wd)

	case http.MethodPut:
		var wd models.WasteDisposal
		if err := json.NewDecoder(r.Body).Decode(&wd); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		if wd.ID == "" || wd.FarmID == "" || wd.DisposalDate == "" || wd.CerCode == "" || wd.WasteDescription == "" || wd.Quantity <= 0 || wd.FirNumber == "" || wd.CarrierName == "" || wd.DisposalSite == "" {
			writeError(w, http.StatusBadRequest, "Missing mandatory waste disposal fields")
			return
		}

		_, err := checkFarmAccess(r, wd.FarmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		dispDate, err := time.Parse("2006-01-02", wd.DisposalDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid disposal date format (must be YYYY-MM-DD)")
			return
		}

		_, err = db.Exec(`
			UPDATE waste_disposals 
			SET disposal_date = $1, cer_code = $2, waste_description = $3, quantity = $4, unit_of_measure = $5, fir_number = $6, carrier_name = $7, disposal_site = $8, notes = $9
			WHERE id = $10 AND farm_id = $11
		`, dispDate, wd.CerCode, wd.WasteDescription, wd.Quantity, wd.UnitOfMeasure, wd.FirNumber, wd.CarrierName, wd.DisposalSite, wd.Notes, wd.ID, wd.FarmID)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, wd)

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		farmID := r.URL.Query().Get("farm_id")
		if id == "" || farmID == "" {
			writeError(w, http.StatusBadRequest, "Missing id or farm_id parameter")
			return
		}

		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		_, err = db.Exec("DELETE FROM waste_disposals WHERE id = $1 AND farm_id = $2", id, farmID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func nullableUUID(s string) interface{} {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

func HandleHarvests(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	switch r.Method {
	case http.MethodGet:
		farmID := r.URL.Query().Get("farm_id")
		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator", "read_only"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		var rows *sql.Rows
		baseSelect := `SELECT id, farm_id, plot_id, plot_crop_id, harvest_date, crop_name, raw_quantity, raw_unit, transformed_product, transformed_quantity, transformed_unit, transformation_location, lot_number, notes, created_at FROM harvests`
		if farmID != "" {
			rows, err = db.Query(baseSelect+" WHERE farm_id = $1 ORDER BY harvest_date DESC, created_at DESC", farmID)
		} else {
			rows, err = db.Query(baseSelect + " ORDER BY harvest_date DESC, created_at DESC")
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		harvests := []models.Harvest{}
		for rows.Next() {
			var h models.Harvest
			var hDate time.Time
			var plotID, plotCropID, transProd, transUnit, transLoc, lotNum, notes sql.NullString
			var transQty sql.NullFloat64
			err := rows.Scan(
				&h.ID, &h.FarmID, &plotID, &plotCropID, &hDate, &h.CropName,
				&h.RawQuantity, &h.RawUnit, &transProd, &transQty, &transUnit,
				&transLoc, &lotNum, &notes, &h.CreatedAt,
			)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			h.HarvestDate = hDate.Format("2006-01-02")
			h.PlotID = plotID.String
			h.PlotCropID = plotCropID.String
			h.TransformedProduct = transProd.String
			if transQty.Valid {
				h.TransformedQuantity = transQty.Float64
			}
			h.TransformedUnit = transUnit.String
			h.TransformationLocation = transLoc.String
			h.LotNumber = lotNum.String
			h.Notes = notes.String
			harvests = append(harvests, h)
		}
		writeJSON(w, http.StatusOK, harvests)

	case http.MethodPost:
		var h models.Harvest
		if err := json.NewDecoder(r.Body).Decode(&h); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}
		if h.FarmID == "" || h.HarvestDate == "" || strings.TrimSpace(h.CropName) == "" || h.RawQuantity <= 0 {
			writeError(w, http.StatusBadRequest, "Missing mandatory harvest fields")
			return
		}
		if strings.TrimSpace(h.RawUnit) == "" {
			h.RawUnit = "kg"
		}
		if strings.TrimSpace(h.TransformedUnit) == "" {
			h.TransformedUnit = "kg"
		}

		_, err := checkFarmAccess(r, h.FarmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		hDate, err := time.Parse("2006-01-02", h.HarvestDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid harvest date format (must be YYYY-MM-DD)")
			return
		}

		err = db.QueryRow(`
			INSERT INTO harvests (farm_id, plot_id, plot_crop_id, harvest_date, crop_name, raw_quantity, raw_unit, transformed_product, transformed_quantity, transformed_unit, transformation_location, lot_number, notes)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
			RETURNING id, created_at
		`, h.FarmID, nullableUUID(h.PlotID), nullableUUID(h.PlotCropID), hDate, strings.TrimSpace(h.CropName), h.RawQuantity, h.RawUnit, h.TransformedProduct, h.TransformedQuantity, h.TransformedUnit, h.TransformationLocation, h.LotNumber, h.Notes).Scan(&h.ID, &h.CreatedAt)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, h)

	case http.MethodPut:
		var h models.Harvest
		if err := json.NewDecoder(r.Body).Decode(&h); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}
		if h.ID == "" || h.FarmID == "" || h.HarvestDate == "" || strings.TrimSpace(h.CropName) == "" || h.RawQuantity <= 0 {
			writeError(w, http.StatusBadRequest, "Missing mandatory harvest fields")
			return
		}
		if strings.TrimSpace(h.RawUnit) == "" {
			h.RawUnit = "kg"
		}
		if strings.TrimSpace(h.TransformedUnit) == "" {
			h.TransformedUnit = "kg"
		}

		_, err := checkFarmAccess(r, h.FarmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		hDate, err := time.Parse("2006-01-02", h.HarvestDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid harvest date format (must be YYYY-MM-DD)")
			return
		}

		_, err = db.Exec(`
			UPDATE harvests
			SET plot_id = $1, plot_crop_id = $2, harvest_date = $3, crop_name = $4, raw_quantity = $5, raw_unit = $6,
			    transformed_product = $7, transformed_quantity = $8, transformed_unit = $9, transformation_location = $10,
			    lot_number = $11, notes = $12
			WHERE id = $13 AND farm_id = $14
		`, nullableUUID(h.PlotID), nullableUUID(h.PlotCropID), hDate, strings.TrimSpace(h.CropName), h.RawQuantity, h.RawUnit, h.TransformedProduct, h.TransformedQuantity, h.TransformedUnit, h.TransformationLocation, h.LotNumber, h.Notes, h.ID, h.FarmID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, h)

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		farmID := r.URL.Query().Get("farm_id")
		if id == "" || farmID == "" {
			writeError(w, http.StatusBadRequest, "Missing id or farm_id parameter")
			return
		}

		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		_, err = db.Exec("DELETE FROM harvests WHERE id = $1 AND farm_id = $2", id, farmID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func HandleAgronomicLogs(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	switch r.Method {
	case http.MethodGet:
		farmID := r.URL.Query().Get("farm_id")
		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator", "read_only"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		var rows *sql.Rows
		baseSelect := `SELECT id, farm_id, plot_id, operator_id, tractor_id, log_date, category, operation_name, product_or_material, quantity, unit, nitrogen_pct, fertilizer_type, duration_hours, notes, created_at FROM agronomic_logs`
		if farmID != "" {
			rows, err = db.Query(baseSelect+" WHERE farm_id = $1 ORDER BY log_date DESC, created_at DESC", farmID)
		} else {
			rows, err = db.Query(baseSelect + " ORDER BY log_date DESC, created_at DESC")
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		logs := []models.AgronomicLog{}
		for rows.Next() {
			var a models.AgronomicLog
			var lDate time.Time
			var plotID, opID, trID, prod, unit, fertType, notes sql.NullString
			var qty, nPct, dur sql.NullFloat64
			err := rows.Scan(
				&a.ID, &a.FarmID, &plotID, &opID, &trID, &lDate, &a.Category, &a.OperationName,
				&prod, &qty, &unit, &nPct, &fertType, &dur, &notes, &a.CreatedAt,
			)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			a.LogDate = lDate.Format("2006-01-02")
			a.PlotID = plotID.String
			a.OperatorID = opID.String
			a.TractorID = trID.String
			a.ProductOrMaterial = prod.String
			if qty.Valid {
				a.Quantity = qty.Float64
			}
			a.Unit = unit.String
			if nPct.Valid {
				a.NitrogenPct = nPct.Float64
			}
			a.FertilizerType = fertType.String
			if dur.Valid {
				a.DurationHours = dur.Float64
			}
			a.Notes = notes.String
			logs = append(logs, a)
		}
		writeJSON(w, http.StatusOK, logs)

	case http.MethodPost:
		var a models.AgronomicLog
		if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}
		if a.FarmID == "" || a.LogDate == "" || strings.TrimSpace(a.Category) == "" || strings.TrimSpace(a.OperationName) == "" {
			writeError(w, http.StatusBadRequest, "Missing mandatory agronomic log fields")
			return
		}

		_, err := checkFarmAccess(r, a.FarmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		lDate, err := time.Parse("2006-01-02", a.LogDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid log date format (must be YYYY-MM-DD)")
			return
		}

		if strings.TrimSpace(a.FertilizerType) == "" {
			a.FertilizerType = "organic"
		}

		err = db.QueryRow(`
			INSERT INTO agronomic_logs (farm_id, plot_id, operator_id, tractor_id, log_date, category, operation_name, product_or_material, quantity, unit, nitrogen_pct, fertilizer_type, duration_hours, notes)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
			RETURNING id, created_at
		`, a.FarmID, nullableUUID(a.PlotID), nullableUUID(a.OperatorID), nullableUUID(a.TractorID), lDate, strings.TrimSpace(a.Category), strings.TrimSpace(a.OperationName), a.ProductOrMaterial, a.Quantity, a.Unit, a.NitrogenPct, a.FertilizerType, a.DurationHours, a.Notes).Scan(&a.ID, &a.CreatedAt)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		if a.UpdateTractorHours && strings.TrimSpace(a.TractorID) != "" && a.DurationHours > 0 {
			_, _ = db.Exec("UPDATE tractors SET working_hours = COALESCE(working_hours, 0) + $1 WHERE id = $2 AND farm_id = $3", a.DurationHours, a.TractorID, a.FarmID)
		}

		writeJSON(w, http.StatusCreated, a)

	case http.MethodPut:
		var a models.AgronomicLog
		if err := json.NewDecoder(r.Body).Decode(&a); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}
		if a.ID == "" || a.FarmID == "" || a.LogDate == "" || strings.TrimSpace(a.Category) == "" || strings.TrimSpace(a.OperationName) == "" {
			writeError(w, http.StatusBadRequest, "Missing mandatory agronomic log fields")
			return
		}

		_, err := checkFarmAccess(r, a.FarmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		lDate, err := time.Parse("2006-01-02", a.LogDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid log date format (must be YYYY-MM-DD)")
			return
		}

		if strings.TrimSpace(a.FertilizerType) == "" {
			a.FertilizerType = "organic"
		}

		_, err = db.Exec(`
			UPDATE agronomic_logs
			SET plot_id = $1, operator_id = $2, tractor_id = $3, log_date = $4, category = $5, operation_name = $6,
			    product_or_material = $7, quantity = $8, unit = $9, nitrogen_pct = $10, fertilizer_type = $11, duration_hours = $12, notes = $13
			WHERE id = $14 AND farm_id = $15
		`, nullableUUID(a.PlotID), nullableUUID(a.OperatorID), nullableUUID(a.TractorID), lDate, strings.TrimSpace(a.Category), strings.TrimSpace(a.OperationName), a.ProductOrMaterial, a.Quantity, a.Unit, a.NitrogenPct, a.FertilizerType, a.DurationHours, a.Notes, a.ID, a.FarmID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, a)

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		farmID := r.URL.Query().Get("farm_id")
		if id == "" || farmID == "" {
			writeError(w, http.StatusBadRequest, "Missing id or farm_id parameter")
			return
		}

		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		_, err = db.Exec("DELETE FROM agronomic_logs WHERE id = $1 AND farm_id = $2", id, farmID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func HandleMachineryMaintenance(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	switch r.Method {
	case http.MethodGet:
		farmID := r.URL.Query().Get("farm_id")
		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator", "read_only"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		var rows *sql.Rows
		baseSelect := `SELECT id, farm_id, tractor_id, sprayer_id, maintenance_date, maintenance_type, description, hours_at_maintenance, next_service_hours, next_due_date, cost_eur, provider, notes, created_at FROM machinery_maintenance`
		if farmID != "" {
			rows, err = db.Query(baseSelect+" WHERE farm_id = $1 ORDER BY maintenance_date DESC, created_at DESC", farmID)
		} else {
			rows, err = db.Query(baseSelect + " ORDER BY maintenance_date DESC, created_at DESC")
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		items := []models.MachineryMaintenance{}
		for rows.Next() {
			var m models.MachineryMaintenance
			var mDate time.Time
			var trID, spID, prov, notes sql.NullString
			var hAt, nextH, cost sql.NullFloat64
			var nextDue sql.NullTime
			err := rows.Scan(
				&m.ID, &m.FarmID, &trID, &spID, &mDate, &m.MaintenanceType, &m.Description,
				&hAt, &nextH, &nextDue, &cost, &prov, &notes, &m.CreatedAt,
			)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			m.MaintenanceDate = mDate.Format("2006-01-02")
			m.TractorID = trID.String
			m.SprayerID = spID.String
			if hAt.Valid {
				m.HoursAtMaintenance = hAt.Float64
			}
			if nextH.Valid {
				m.NextServiceHours = nextH.Float64
			}
			if nextDue.Valid {
				m.NextDueDate = nextDue.Time.Format("2006-01-02")
			}
			if cost.Valid {
				m.CostEur = cost.Float64
			}
			m.Provider = prov.String
			m.Notes = notes.String
			items = append(items, m)
		}
		writeJSON(w, http.StatusOK, items)

	case http.MethodPost:
		var m models.MachineryMaintenance
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}
		if m.FarmID == "" || m.MaintenanceDate == "" || strings.TrimSpace(m.MaintenanceType) == "" || strings.TrimSpace(m.Description) == "" {
			writeError(w, http.StatusBadRequest, "Missing mandatory maintenance fields")
			return
		}
		if strings.TrimSpace(m.TractorID) == "" && strings.TrimSpace(m.SprayerID) == "" {
			writeError(w, http.StatusBadRequest, "Select a tractor or a sprayer")
			return
		}

		_, err := checkFarmAccess(r, m.FarmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		mDate, err := time.Parse("2006-01-02", m.MaintenanceDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid maintenance date format (must be YYYY-MM-DD)")
			return
		}

		var nextDuePtr interface{} = nil
		var nextDueTime time.Time
		if strings.TrimSpace(m.NextDueDate) != "" {
			d, err := time.Parse("2006-01-02", m.NextDueDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid next due date format (must be YYYY-MM-DD)")
				return
			}
			nextDueTime = d
			nextDuePtr = d
		}

		err = db.QueryRow(`
			INSERT INTO machinery_maintenance (farm_id, tractor_id, sprayer_id, maintenance_date, maintenance_type, description, hours_at_maintenance, next_service_hours, next_due_date, cost_eur, provider, notes)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			RETURNING id, created_at
		`, m.FarmID, nullableUUID(m.TractorID), nullableUUID(m.SprayerID), mDate, strings.TrimSpace(m.MaintenanceType), strings.TrimSpace(m.Description), m.HoursAtMaintenance, m.NextServiceHours, nextDuePtr, m.CostEur, m.Provider, m.Notes).Scan(&m.ID, &m.CreatedAt)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		if m.UpdateMachinery {
			if strings.TrimSpace(m.TractorID) != "" {
				if m.MaintenanceType == "service" {
					if m.HoursAtMaintenance > 0 && m.NextServiceHours > 0 {
						_, _ = db.Exec("UPDATE tractors SET last_service_hours = $1, next_service_hours = $2 WHERE id = $3 AND farm_id = $4", m.HoursAtMaintenance, m.NextServiceHours, m.TractorID, m.FarmID)
					} else if m.NextServiceHours > 0 {
						_, _ = db.Exec("UPDATE tractors SET next_service_hours = $1 WHERE id = $2 AND farm_id = $3", m.NextServiceHours, m.TractorID, m.FarmID)
					}
				} else if m.MaintenanceType == "inspection" && nextDuePtr != nil {
					_, _ = db.Exec("UPDATE tractors SET last_revision_date = $1, next_revision_date = $2 WHERE id = $3 AND farm_id = $4", mDate, nextDueTime, m.TractorID, m.FarmID)
				} else if m.MaintenanceType == "insurance" && nextDuePtr != nil {
					_, _ = db.Exec("UPDATE tractors SET insurance_expiration_date = $1 WHERE id = $2 AND farm_id = $3", nextDueTime, m.TractorID, m.FarmID)
				}
			}
			if strings.TrimSpace(m.SprayerID) != "" && m.MaintenanceType == "calibration" && nextDuePtr != nil {
				_, _ = db.Exec("UPDATE sprayers SET last_calibration_date = $1, next_calibration_date = $2 WHERE id = $3 AND farm_id = $4", mDate, nextDueTime, m.SprayerID, m.FarmID)
			}
		}

		writeJSON(w, http.StatusCreated, m)

	case http.MethodPut:
		var m models.MachineryMaintenance
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}
		if m.ID == "" || m.FarmID == "" || m.MaintenanceDate == "" || strings.TrimSpace(m.MaintenanceType) == "" || strings.TrimSpace(m.Description) == "" {
			writeError(w, http.StatusBadRequest, "Missing mandatory maintenance fields")
			return
		}

		_, err := checkFarmAccess(r, m.FarmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		mDate, err := time.Parse("2006-01-02", m.MaintenanceDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid maintenance date format (must be YYYY-MM-DD)")
			return
		}

		var nextDuePtr interface{} = nil
		if strings.TrimSpace(m.NextDueDate) != "" {
			d, err := time.Parse("2006-01-02", m.NextDueDate)
			if err != nil {
				writeError(w, http.StatusBadRequest, "Invalid next due date format (must be YYYY-MM-DD)")
				return
			}
			nextDuePtr = d
		}

		_, err = db.Exec(`
			UPDATE machinery_maintenance
			SET tractor_id = $1, sprayer_id = $2, maintenance_date = $3, maintenance_type = $4, description = $5,
			    hours_at_maintenance = $6, next_service_hours = $7, next_due_date = $8, cost_eur = $9, provider = $10, notes = $11
			WHERE id = $12 AND farm_id = $13
		`, nullableUUID(m.TractorID), nullableUUID(m.SprayerID), mDate, strings.TrimSpace(m.MaintenanceType), strings.TrimSpace(m.Description), m.HoursAtMaintenance, m.NextServiceHours, nextDuePtr, m.CostEur, m.Provider, m.Notes, m.ID, m.FarmID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, m)

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		farmID := r.URL.Query().Get("farm_id")
		if id == "" || farmID == "" {
			writeError(w, http.StatusBadRequest, "Missing id or farm_id parameter")
			return
		}

		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		_, err = db.Exec("DELETE FROM machinery_maintenance WHERE id = $1 AND farm_id = $2", id, farmID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func HandleTransactions(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	switch r.Method {
	case http.MethodGet:
		farmID := r.URL.Query().Get("farm_id")
		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator", "read_only"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		var rows *sql.Rows
		baseSelect := `SELECT id, farm_id, plot_id, transaction_date, transaction_type, category, description, amount_eur, crop_name, counterparty, notes, created_at FROM farm_transactions`
		if farmID != "" {
			rows, err = db.Query(baseSelect+" WHERE farm_id = $1 ORDER BY transaction_date DESC, created_at DESC", farmID)
		} else {
			rows, err = db.Query(baseSelect + " ORDER BY transaction_date DESC, created_at DESC")
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		items := []models.FarmTransaction{}
		for rows.Next() {
			var t models.FarmTransaction
			var tDate time.Time
			var plotID, cropName, counterparty, notes sql.NullString
			err := rows.Scan(
				&t.ID, &t.FarmID, &plotID, &tDate, &t.TransactionType, &t.Category,
				&t.Description, &t.AmountEur, &cropName, &counterparty, &notes, &t.CreatedAt,
			)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			t.TransactionDate = tDate.Format("2006-01-02")
			t.PlotID = plotID.String
			t.CropName = cropName.String
			t.Counterparty = counterparty.String
			t.Notes = notes.String
			items = append(items, t)
		}
		writeJSON(w, http.StatusOK, items)

	case http.MethodPost:
		var t models.FarmTransaction
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}
		if t.FarmID == "" || t.TransactionDate == "" || (t.TransactionType != "expense" && t.TransactionType != "income") || strings.TrimSpace(t.Category) == "" || strings.TrimSpace(t.Description) == "" || t.AmountEur <= 0 {
			writeError(w, http.StatusBadRequest, "Missing or invalid transaction fields")
			return
		}

		_, err := checkFarmAccess(r, t.FarmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		tDate, err := time.Parse("2006-01-02", t.TransactionDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid transaction date format (must be YYYY-MM-DD)")
			return
		}

		err = db.QueryRow(`
			INSERT INTO farm_transactions (farm_id, plot_id, transaction_date, transaction_type, category, description, amount_eur, crop_name, counterparty, notes)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING id, created_at
		`, t.FarmID, nullableUUID(t.PlotID), tDate, t.TransactionType, strings.TrimSpace(t.Category), strings.TrimSpace(t.Description), t.AmountEur, t.CropName, t.Counterparty, t.Notes).Scan(&t.ID, &t.CreatedAt)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, t)

	case http.MethodPut:
		var t models.FarmTransaction
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}
		if t.ID == "" || t.FarmID == "" || t.TransactionDate == "" || (t.TransactionType != "expense" && t.TransactionType != "income") || strings.TrimSpace(t.Category) == "" || strings.TrimSpace(t.Description) == "" || t.AmountEur <= 0 {
			writeError(w, http.StatusBadRequest, "Missing or invalid transaction fields")
			return
		}

		_, err := checkFarmAccess(r, t.FarmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		tDate, err := time.Parse("2006-01-02", t.TransactionDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid transaction date format (must be YYYY-MM-DD)")
			return
		}

		_, err = db.Exec(`
			UPDATE farm_transactions
			SET plot_id = $1, transaction_date = $2, transaction_type = $3, category = $4,
			    description = $5, amount_eur = $6, crop_name = $7, counterparty = $8, notes = $9
			WHERE id = $10 AND farm_id = $11
		`, nullableUUID(t.PlotID), tDate, t.TransactionType, strings.TrimSpace(t.Category), strings.TrimSpace(t.Description), t.AmountEur, t.CropName, t.Counterparty, t.Notes, t.ID, t.FarmID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, t)

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		farmID := r.URL.Query().Get("farm_id")
		if id == "" || farmID == "" {
			writeError(w, http.StatusBadRequest, "Missing id or farm_id parameter")
			return
		}

		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		_, err = db.Exec("DELETE FROM farm_transactions WHERE id = $1 AND farm_id = $2", id, farmID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

func parseOptionalDate(val string) (sql.NullTime, error) {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return sql.NullTime{Valid: false}, nil
	}
	parsed, err := time.Parse("2006-01-02", trimmed)
	if err != nil {
		return sql.NullTime{}, err
	}
	return sql.NullTime{Time: parsed, Valid: true}, nil
}

func normalizeFieldTaskFields(ft *models.FieldTask) {
	ft.Title = strings.TrimSpace(ft.Title)
	ft.Category = strings.TrimSpace(ft.Category)
	ft.Scope = strings.TrimSpace(ft.Scope)
	ft.DueLabel = strings.TrimSpace(ft.DueLabel)
	ft.ToolsMaterials = strings.TrimSpace(ft.ToolsMaterials)
	ft.Notes = strings.TrimSpace(ft.Notes)

	switch strings.ToLower(strings.TrimSpace(ft.Priority)) {
	case "high", "alta":
		ft.Priority = "high"
	case "low", "bassa":
		ft.Priority = "low"
	default:
		ft.Priority = "medium"
	}

	switch strings.ToLower(strings.TrimSpace(ft.Status)) {
	case "in_progress", "in corso":
		ft.Status = "in_progress"
	case "completed", "completato":
		ft.Status = "completed"
	default:
		ft.Status = "todo"
	}
}

// HandleFieldTasks handles CRUD for field_tasks
func HandleFieldTasks(w http.ResponseWriter, r *http.Request) {
	db := database.DB

	switch r.Method {
	case http.MethodGet:
		farmID := r.URL.Query().Get("farm_id")
		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator", "read_only"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		baseSelect := `SELECT id, farm_id, plot_id, agronomic_log_id, task_number, title, category, scope, priority, status, due_label, due_date, tools_materials, notes, completed_at, created_at FROM field_tasks`
		orderClause := ` ORDER BY CASE status WHEN 'in_progress' THEN 1 WHEN 'todo' THEN 2 ELSE 3 END, CASE priority WHEN 'high' THEN 1 WHEN 'medium' THEN 2 ELSE 3 END, task_number ASC, created_at DESC`

		var rows *sql.Rows
		if farmID != "" {
			rows, err = db.Query(baseSelect+" WHERE farm_id = $1"+orderClause, farmID)
		} else {
			rows, err = db.Query(baseSelect + orderClause)
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		tasks := []models.FieldTask{}
		for rows.Next() {
			var ft models.FieldTask
			var plotID, logID, scope, dueLabel, tools, notes sql.NullString
			var taskNum sql.NullInt64
			var dueDate, completedAt sql.NullTime

			err := rows.Scan(
				&ft.ID, &ft.FarmID, &plotID, &logID, &taskNum, &ft.Title, &ft.Category,
				&scope, &ft.Priority, &ft.Status, &dueLabel, &dueDate, &tools, &notes,
				&completedAt, &ft.CreatedAt,
			)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			ft.PlotID = plotID.String
			ft.AgronomicLogID = logID.String
			if taskNum.Valid {
				ft.TaskNumber = int(taskNum.Int64)
			}
			ft.Scope = scope.String
			ft.DueLabel = dueLabel.String
			if dueDate.Valid {
				ft.DueDate = dueDate.Time.Format("2006-01-02")
			}
			ft.ToolsMaterials = tools.String
			ft.Notes = notes.String
			if completedAt.Valid {
				ft.CompletedAt = completedAt.Time.Format("2006-01-02")
			}
			tasks = append(tasks, ft)
		}
		writeJSON(w, http.StatusOK, tasks)

	case http.MethodPost:
		var ft models.FieldTask
		if err := json.NewDecoder(r.Body).Decode(&ft); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}
		normalizeFieldTaskFields(&ft)
		if ft.FarmID == "" || ft.Title == "" || ft.Category == "" {
			writeError(w, http.StatusBadRequest, "Missing mandatory field task fields")
			return
		}

		_, err := checkFarmAccess(r, ft.FarmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		dueDateVal, err := parseOptionalDate(ft.DueDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid due_date format (must be YYYY-MM-DD)")
			return
		}
		if ft.Status == "completed" && strings.TrimSpace(ft.CompletedAt) == "" {
			ft.CompletedAt = time.Now().Format("2006-01-02")
		}
		completedAtVal, err := parseOptionalDate(ft.CompletedAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid completed_at format (must be YYYY-MM-DD)")
			return
		}

		if ft.TaskNumber <= 0 {
			var nextNum int
			_ = db.QueryRow("SELECT COALESCE(MAX(task_number), 0) + 1 FROM field_tasks WHERE farm_id = $1", ft.FarmID).Scan(&nextNum)
			ft.TaskNumber = nextNum
		}

		err = db.QueryRow(`
			INSERT INTO field_tasks (farm_id, plot_id, agronomic_log_id, task_number, title, category, scope, priority, status, due_label, due_date, tools_materials, notes, completed_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
			RETURNING id, created_at
		`, ft.FarmID, nullableUUID(ft.PlotID), nullableUUID(ft.AgronomicLogID), ft.TaskNumber, ft.Title, ft.Category, ft.Scope, ft.Priority, ft.Status, ft.DueLabel, dueDateVal, ft.ToolsMaterials, ft.Notes, completedAtVal).Scan(&ft.ID, &ft.CreatedAt)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, ft)

	case http.MethodPut:
		var ft models.FieldTask
		if err := json.NewDecoder(r.Body).Decode(&ft); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}
		normalizeFieldTaskFields(&ft)
		if ft.ID == "" || ft.FarmID == "" || ft.Title == "" || ft.Category == "" {
			writeError(w, http.StatusBadRequest, "Missing mandatory field task fields")
			return
		}

		_, err := checkFarmAccess(r, ft.FarmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		dueDateVal, err := parseOptionalDate(ft.DueDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid due_date format (must be YYYY-MM-DD)")
			return
		}
		if ft.Status == "completed" && strings.TrimSpace(ft.CompletedAt) == "" {
			ft.CompletedAt = time.Now().Format("2006-01-02")
		} else if ft.Status != "completed" {
			ft.CompletedAt = ""
		}
		completedAtVal, err := parseOptionalDate(ft.CompletedAt)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid completed_at format (must be YYYY-MM-DD)")
			return
		}

		_, err = db.Exec(`
			UPDATE field_tasks
			SET plot_id = $1, agronomic_log_id = $2, task_number = $3, title = $4, category = $5,
			    scope = $6, priority = $7, status = $8, due_label = $9, due_date = $10,
			    tools_materials = $11, notes = $12, completed_at = $13
			WHERE id = $14 AND farm_id = $15
		`, nullableUUID(ft.PlotID), nullableUUID(ft.AgronomicLogID), ft.TaskNumber, ft.Title, ft.Category, ft.Scope, ft.Priority, ft.Status, ft.DueLabel, dueDateVal, ft.ToolsMaterials, ft.Notes, completedAtVal, ft.ID, ft.FarmID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, ft)

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		farmID := r.URL.Query().Get("farm_id")
		if id == "" || farmID == "" {
			writeError(w, http.StatusBadRequest, "Missing id or farm_id parameter")
			return
		}

		_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator"})
		if err != nil {
			if strings.Contains(err.Error(), "unauthorized") {
				writeError(w, http.StatusUnauthorized, err.Error())
			} else {
				writeError(w, http.StatusForbidden, err.Error())
			}
			return
		}

		_, err = db.Exec("DELETE FROM field_tasks WHERE id = $1 AND farm_id = $2", id, farmID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}


