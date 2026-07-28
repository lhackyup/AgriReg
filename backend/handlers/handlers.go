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

// Enable CORS middleware
func EnableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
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

	// Parse multipart form (up to 20MB files)
	err := r.ParseMultipartForm(20 << 20)
	if err != nil {
		writeError(w, http.StatusBadRequest, "Failed to parse multipart form")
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
			rows, err = db.Query("SELECT id, company_name, vat_number, tax_code, owner_name, address, municipality, postal_code, province, created_at FROM farms")
		} else {
			// Retrieve only farms mapped to this specific user
			rows, err = db.Query(`
				SELECT f.id, f.company_name, f.vat_number, f.tax_code, f.owner_name, f.address, f.municipality, f.postal_code, f.province, f.created_at 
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
			var taxCodeNull sql.NullString
			var addressNull sql.NullString
			err := rows.Scan(&f.ID, &f.CompanyName, &f.VatNumber, &taxCodeNull, &f.OwnerName, &addressNull, &f.Municipality, &f.PostalCode, &f.Province, &f.CreatedAt)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			if taxCodeNull.Valid {
				f.TaxCode = taxCodeNull.String
			}
			if addressNull.Valid {
				f.Address = addressNull.String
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

		if f.CompanyName == "" || f.VatNumber == "" || f.OwnerName == "" || f.Municipality == "" {
			writeError(w, http.StatusBadRequest, "Missing mandatory farm fields")
			return
		}

		var taxCode *string
		trimmedTaxCode := strings.TrimSpace(f.TaxCode)
		if trimmedTaxCode != "" {
			taxCode = &trimmedTaxCode
		}

		err := db.QueryRow(`
			INSERT INTO farms (company_name, vat_number, tax_code, owner_name, address, municipality, postal_code, province)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id, created_at
		`, f.CompanyName, f.VatNumber, taxCode, f.OwnerName, f.Address, f.Municipality, f.PostalCode, f.Province).Scan(&f.ID, &f.CreatedAt)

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
			rows, err = db.Query("SELECT id, farm_id, name, license_number, license_expiration_date, created_at FROM operators WHERE farm_id = $1", farmID)
		} else {
			rows, err = db.Query("SELECT id, farm_id, name, license_number, license_expiration_date, created_at FROM operators")
		}

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		ops := []models.Operator{}
		for rows.Next() {
			var o models.Operator
			var expTime time.Time
			err := rows.Scan(&o.ID, &o.FarmID, &o.Name, &o.LicenseNumber, &expTime, &o.CreatedAt)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			o.LicenseExpirationDate = expTime.Format("2006-01-02")
			ops = append(ops, o)
		}
		writeJSON(w, http.StatusOK, ops)

	case http.MethodPost:
		var o models.Operator
		if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		if o.FarmID == "" || o.Name == "" || o.LicenseNumber == "" || o.LicenseExpirationDate == "" {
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

		expDate, err := time.Parse("2006-01-02", o.LicenseExpirationDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid license expiration date format (must be YYYY-MM-DD)")
			return
		}

		err = db.QueryRow(`
			INSERT INTO operators (farm_id, name, license_number, license_expiration_date)
			VALUES ($1, $2, $3, $4)
			RETURNING id, created_at
		`, o.FarmID, o.Name, o.LicenseNumber, expDate).Scan(&o.ID, &o.CreatedAt)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, o)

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
			rows, err = db.Query("SELECT id, farm_id, brand, model, last_calibration_date, average_water_volume, created_at FROM sprayers WHERE farm_id = $1", farmID)
		} else {
			rows, err = db.Query("SELECT id, farm_id, brand, model, last_calibration_date, average_water_volume, created_at FROM sprayers")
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
			err := rows.Scan(&s.ID, &s.FarmID, &s.Brand, &s.Model, &calDate, &s.AverageWaterVolume, &s.CreatedAt)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			s.LastCalibrationDate = calDate.Format("2006-01-02")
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

		err = db.QueryRow(`
			INSERT INTO sprayers (farm_id, brand, model, last_calibration_date, average_water_volume)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id, created_at
		`, s.FarmID, s.Brand, s.Model, calDate, s.AverageWaterVolume).Scan(&s.ID, &s.CreatedAt)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, s)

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
			var wkt sql.NullString
			err := rows.Scan(&p.ID, &p.FarmID, &gsaa, &p.Name, &p.Municipality, &p.CadastralSheet, &p.CadastralParcel, &p.AreaHectares, &wkt, &p.CreatedAt)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			p.GsaaCode = gsaa.String
			p.WKTGeom = wkt.String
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

		// Insert with PostGIS polygon geometry if WKT is provided
		if p.WKTGeom != "" {
			err = db.QueryRow(`
				INSERT INTO plots (farm_id, gsaa_code, name, municipality, cadastral_sheet, cadastral_parcel, area_hectares, geom)
				VALUES ($1, $2, $3, $4, $5, $6, $7, ST_GeomFromText($8, 4326))
				RETURNING id, created_at
			`, p.FarmID, p.GsaaCode, p.Name, p.Municipality, p.CadastralSheet, p.CadastralParcel, p.AreaHectares, p.WKTGeom).Scan(&p.ID, &p.CreatedAt)
		} else {
			err = db.QueryRow(`
				INSERT INTO plots (farm_id, gsaa_code, name, municipality, cadastral_sheet, cadastral_parcel, area_hectares)
				VALUES ($1, $2, $3, $4, $5, $6, $7)
				RETURNING id, created_at
			`, p.FarmID, p.GsaaCode, p.Name, p.Municipality, p.CadastralSheet, p.CadastralParcel, p.AreaHectares).Scan(&p.ID, &p.CreatedAt)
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

		// Update with PostGIS polygon geometry if WKT is provided
		if p.WKTGeom != "" {
			_, err = db.Exec(`
				UPDATE plots 
				SET farm_id = $1, gsaa_code = $2, name = $3, municipality = $4, cadastral_sheet = $5, cadastral_parcel = $6, area_hectares = $7, geom = ST_GeomFromText($8, 4326)
				WHERE id = $9
			`, p.FarmID, p.GsaaCode, p.Name, p.Municipality, p.CadastralSheet, p.CadastralParcel, p.AreaHectares, p.WKTGeom, p.ID)
		} else {
			_, err = db.Exec(`
				UPDATE plots 
				SET farm_id = $1, gsaa_code = $2, name = $3, municipality = $4, cadastral_sheet = $5, cadastral_parcel = $6, area_hectares = $7, geom = NULL
				WHERE id = $8
			`, p.FarmID, p.GsaaCode, p.Name, p.Municipality, p.CadastralSheet, p.CadastralParcel, p.AreaHectares, p.ID)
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
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "success", "message": "Plot deleted successfully"})

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// Pesticides Search/Catalog Handler (with dynamic sorting and pagination)
func HandlePesticides(w http.ResponseWriter, r *http.Request) {
	db := database.DB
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

	// Parse multipart form (up to 5MB files)
	err := r.ParseMultipartForm(5 << 20)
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
			rows, err = db.Query("SELECT id, farm_id, purchase_date, registration_number, purchased_quantity, invoice_number, invoice_attachment_path, created_at FROM purchases WHERE farm_id = $1", farmID)
		} else {
			rows, err = db.Query("SELECT id, farm_id, purchase_date, registration_number, purchased_quantity, invoice_number, invoice_attachment_path, created_at FROM purchases")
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
			err := rows.Scan(&p.ID, &p.FarmID, &pDate, &p.RegistrationNumber, &p.PurchasedQuantity, &p.InvoiceNumber, &attachment, &p.CreatedAt)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			p.PurchaseDate = pDate.Format("2006-01-02")
			p.InvoiceAttachment = attachment.String
			purchases = append(purchases, p)
		}
		writeJSON(w, http.StatusOK, purchases)

	case http.MethodPost:
		var p models.Purchase
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}

		if p.FarmID == "" || p.PurchaseDate == "" || p.RegistrationNumber <= 0 || p.PurchasedQuantity <= 0 || p.InvoiceNumber == "" {
			writeError(w, http.StatusBadRequest, "Missing mandatory purchase fields")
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

		err = db.QueryRow(`
			INSERT INTO purchases (farm_id, purchase_date, registration_number, purchased_quantity, invoice_number, invoice_attachment_path)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id, created_at
		`, p.FarmID, pDate, p.RegistrationNumber, p.PurchasedQuantity, p.InvoiceNumber, p.InvoiceAttachment).Scan(&p.ID, &p.CreatedAt)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, p)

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
			SELECT t.id, t.farm_id, t.plot_id, t.operator_id, t.sprayer_id, t.treatment_date, t.start_time, 
			       t.registration_number, t.total_quantity_used, t.dosage_per_hectare, t.target_pest, 
			       t.eppo_crop_code, t.bbch_stage, t.is_contractor, t.contractor_name, 
			       t.contractor_attachment_path, t.notes, t.created_at,
			       p.safety_interval_days
			FROM treatments t
			JOIN pesticides p ON t.registration_number = p.registration_number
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
			var startTime sql.NullString
			var bbch sql.NullString
			var contrName sql.NullString
			var contrPath sql.NullString
			var notes sql.NullString
			var safetyIntervalDays int

			err := rows.Scan(
				&t.ID, &t.FarmID, &t.PlotID, &t.OperatorID, &sprayerID, &treatDate, &startTime,
				&t.RegistrationNumber, &t.TotalQuantityUsed, &t.DosagePerHectare, &t.TargetPest,
				&t.EppoCropCode, &bbch, &t.IsContractor, &contrName, &contrPath, &notes, &t.CreatedAt,
				&safetyIntervalDays,
			)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}

			t.TreatmentDate = treatDate.Format("2006-01-02")
			t.SprayerID = sprayerID.String
			t.StartTime = formatStartTime(startTime.String)
			t.BbchStage = bbch.String
			t.ContractorName = contrName.String
			t.ContractorAttachmentPath = contrPath.String
			t.Notes = notes.String

			// Apply compliance flags on retrieval
			// Late recording check (>30 days delay between treatment date and registration/current date)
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

		// 1. Check if pesticide is revoked/banned as of treatment date
		var revocationDate sql.NullTime
		err = db.QueryRow("SELECT revocation_date FROM pesticides WHERE registration_number = $1", t.RegistrationNumber).Scan(&revocationDate)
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
		var licenseExpirationDate time.Time
		var operatorName string
		err = db.QueryRow("SELECT name, license_expiration_date FROM operators WHERE id = $1", t.OperatorID).Scan(&operatorName, &licenseExpirationDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Operator not found")
			return
		}

		if treatDate.After(licenseExpirationDate) {
			writeError(w, http.StatusForbidden, fmt.Sprintf("CRITICAL COMPLIANCE VIOLATION: Operator %s's license (patentino) expired on %s. Cannot log treatment on %s.", 
				operatorName, licenseExpirationDate.Format("2006-01-02"), t.TreatmentDate))
			return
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
		var sTime interface{} = nil
		if t.StartTime != "" {
			sTime = t.StartTime
		}

		err = db.QueryRow(`
			INSERT INTO treatments (
				farm_id, plot_id, operator_id, sprayer_id, treatment_date, start_time, 
				registration_number, total_quantity_used, dosage_per_hectare, target_pest, 
				eppo_crop_code, bbch_stage, is_contractor, contractor_name, contractor_attachment_path, notes
			)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
			RETURNING id, created_at
		`, t.FarmID, t.PlotID, t.OperatorID, sID, treatDate, sTime,
			t.RegistrationNumber, t.TotalQuantityUsed, t.DosagePerHectare, t.TargetPest,
			t.EppoCropCode, t.BbchStage, t.IsContractor, t.ContractorName, t.ContractorAttachmentPath, t.Notes).Scan(&t.ID, &t.CreatedAt)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Fetch safety interval to populate safe harvest date in response
		var safetyIntervalDays int
		_ = db.QueryRow("SELECT safety_interval_days FROM pesticides WHERE registration_number = $1", t.RegistrationNumber).Scan(&safetyIntervalDays)
		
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
		SELECT id, company_name, vat_number, tax_code, owner_name, address, municipality, postal_code, province, created_at 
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
			p_lot.name, p_lot.cadastral_sheet, p_lot.cadastral_parcel, p_lot.gsaa_code, p_lot.area_hectares,
			o.name, o.license_number,
			s.brand, s.model,
			pest.commercial_name, pest.registration_number, pest.active_substances, pest.safety_interval_days,
			t.total_quantity_used, t.dosage_per_hectare, t.target_pest, t.eppo_crop_code, t.bbch_stage,
			t.is_contractor, t.contractor_name, t.notes, t.created_at
		FROM treatments t
		JOIN plots p_lot ON t.plot_id = p_lot.id
		JOIN operators o ON t.operator_id = o.id
		LEFT JOIN sprayers s ON t.sprayer_id = s.id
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
		query += fmt.Sprintf(" AND t.treatment_date >= $%d", placeholderIdx)
		args = append(args, startDate)
		placeholderIdx++
	}

	endDate := r.URL.Query().Get("end_date")
	if endDate != "" {
		if _, err := time.Parse("2006-01-02", endDate); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid end_date format, must be YYYY-MM-DD")
			return
		}
		query += fmt.Sprintf(" AND t.treatment_date <= $%d", placeholderIdx)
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
		var bbch sql.NullString
		var contrName sql.NullString
		var notes sql.NullString
		var safetyIntervalDays int

		err := rows.Scan(
			&et.TreatmentID, &treatDate, &sTime,
			&et.PlotName, &et.PlotCadastralSheet, &et.PlotCadastralParcel, &gsaa, &et.PlotAreaHectares,
			&et.OperatorName, &et.OperatorLicense,
			&sBrand, &sModel,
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

		// 1. Check if pesticide is revoked/banned as of treatment date
		var revocationDate sql.NullTime
		err = db.QueryRow("SELECT revocation_date FROM pesticides WHERE registration_number = $1", t.RegistrationNumber).Scan(&revocationDate)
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
		var licenseExpirationDate time.Time
		var operatorName string
		err = db.QueryRow("SELECT name, license_expiration_date FROM operators WHERE id = $1", t.OperatorID).Scan(&operatorName, &licenseExpirationDate)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Operator not found")
			return
		}

		if treatDate.After(licenseExpirationDate) {
			writeError(w, http.StatusForbidden, fmt.Sprintf("CRITICAL COMPLIANCE VIOLATION: Operator %s's license (patentino) expired on %s. Cannot log treatment on %s.", 
				operatorName, licenseExpirationDate.Format("2006-01-02"), t.TreatmentDate))
			return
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
		var sTime interface{} = nil
		if t.StartTime != "" {
			sTime = t.StartTime
		}

		_, err = db.Exec(`
			UPDATE treatments SET
				farm_id = $1, plot_id = $2, operator_id = $3, sprayer_id = $4, treatment_date = $5, start_time = $6, 
				registration_number = $7, total_quantity_used = $8, dosage_per_hectare = $9, target_pest = $10, 
				eppo_crop_code = $11, bbch_stage = $12, is_contractor = $13, contractor_name = $14, notes = $15
			WHERE id = $16
		`, t.FarmID, t.PlotID, t.OperatorID, sID, treatDate, sTime, t.RegistrationNumber, 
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

		if f.CompanyName == "" || f.VatNumber == "" || f.OwnerName == "" || f.Municipality == "" || f.PostalCode == "" || f.Province == "" {
			writeError(w, http.StatusBadRequest, "Missing mandatory farm fields")
			return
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

		_, err = db.Exec(`
			UPDATE farms 
			SET company_name = $1, vat_number = $2, tax_code = $3, owner_name = $4, address = $5, municipality = $6, postal_code = $7, province = $8
			WHERE id = $9
		`, f.CompanyName, f.VatNumber, taxCode, f.OwnerName, address, f.Municipality, f.PostalCode, f.Province, farmID)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// Retrieve updated farm to return
		var updatedFarm models.Farm
		var taxCodeNull sql.NullString
		var addressNull sql.NullString
		err = db.QueryRow(`
			SELECT id, company_name, vat_number, tax_code, owner_name, address, municipality, postal_code, province, created_at 
			FROM farms 
			WHERE id = $1
		`, farmID).Scan(&updatedFarm.ID, &updatedFarm.CompanyName, &updatedFarm.VatNumber, &taxCodeNull, &updatedFarm.OwnerName, &addressNull, &updatedFarm.Municipality, &updatedFarm.PostalCode, &updatedFarm.Province, &updatedFarm.CreatedAt)

		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		if taxCodeNull.Valid {
			updatedFarm.TaxCode = taxCodeNull.String
		}
		if addressNull.Valid {
			updatedFarm.Address = addressNull.String
		}

		writeJSON(w, http.StatusOK, updatedFarm)

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

