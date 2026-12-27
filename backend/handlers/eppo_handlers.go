package handlers

import (
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"agrireg/backend/database"
	"agrireg/backend/importer"
	"agrireg/backend/models"
)

// HandleEPPOCodes provides lookup, autocomplete and admin deletion for EPPO codes
func HandleEPPOCodes(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	if r.Method == http.MethodDelete {
		authUser, ok := GetUserFromContext(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "Unauthorized")
			return
		}
		if authUser.Role != "admin" {
			writeError(w, http.StatusForbidden, "Forbidden: only admins can delete EPPO codes")
			return
		}

		code := strings.TrimSpace(r.URL.Query().Get("code"))
		if code == "" {
			writeError(w, http.StatusBadRequest, "Missing code parameter")
			return
		}

		var treatCount, cropCount int
		_ = db.QueryRow("SELECT COUNT(*) FROM treatments WHERE eppo_crop_code = $1", code).Scan(&treatCount)
		_ = db.QueryRow("SELECT COUNT(*) FROM plot_crops WHERE crop_eppo_code = $1", code).Scan(&cropCount)
		if treatCount > 0 || cropCount > 0 {
			writeError(w, http.StatusConflict, "Cannot delete EPPO code: it is referenced by existing treatments or plot crops")
			return
		}

		res, err := db.Exec("DELETE FROM eppo_codes WHERE code = $1", code)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		rowsAff, _ := res.RowsAffected()
		if rowsAff == 0 {
			writeError(w, http.StatusNotFound, "EPPO code not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	searchQuery := r.URL.Query().Get("q")
	searchQuery = strings.TrimSpace(searchQuery)

	eppoType := r.URL.Query().Get("type")
	eppoType = strings.TrimSpace(eppoType)

	var rows *sql.Rows
	var err error

	typeFilter := ""
	if eppoType == "crop" {
		typeFilter = "PFL"
	} else if eppoType == "pest" {
		typeFilter = "PEST"
	}

	if searchQuery != "" {
		likePattern := "%" + searchQuery + "%"
		if typeFilter == "PFL" {
			rows, err = db.Query(`
				SELECT code, scientific_name, english_name, italian_name, eppo_type 
				FROM eppo_codes
				WHERE eppo_type = 'PFL' 
				  AND (code ILIKE $1 OR scientific_name ILIKE $1 OR english_name ILIKE $1 OR italian_name ILIKE $1)
				ORDER BY scientific_name ASC
				LIMIT 50
			`, likePattern)
		} else if typeFilter == "PEST" {
			rows, err = db.Query(`
				SELECT code, scientific_name, english_name, italian_name, eppo_type 
				FROM eppo_codes
				WHERE eppo_type != 'PFL' 
				  AND (code ILIKE $1 OR scientific_name ILIKE $1 OR english_name ILIKE $1 OR italian_name ILIKE $1)
				ORDER BY scientific_name ASC
				LIMIT 50
			`, likePattern)
		} else {
			rows, err = db.Query(`
				SELECT code, scientific_name, english_name, italian_name, eppo_type 
				FROM eppo_codes
				WHERE (code ILIKE $1 OR scientific_name ILIKE $1 OR english_name ILIKE $1 OR italian_name ILIKE $1)
				ORDER BY scientific_name ASC
				LIMIT 50
			`, likePattern)
		}
	} else {
		if typeFilter == "PFL" {
			rows, err = db.Query(`
				SELECT code, scientific_name, english_name, italian_name, eppo_type 
				FROM eppo_codes
				WHERE eppo_type = 'PFL'
				ORDER BY scientific_name ASC
				LIMIT 50
			`)
		} else if typeFilter == "PEST" {
			rows, err = db.Query(`
				SELECT code, scientific_name, english_name, italian_name, eppo_type 
				FROM eppo_codes
				WHERE eppo_type != 'PFL'
				ORDER BY scientific_name ASC
				LIMIT 50
			`)
		} else {
			rows, err = db.Query(`
				SELECT code, scientific_name, english_name, italian_name, eppo_type 
				FROM eppo_codes
				ORDER BY scientific_name ASC
				LIMIT 50
			`)
		}
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer rows.Close()

	list := []models.EPPOCode{}
	for rows.Next() {
		var ec models.EPPOCode
		var enName, itName sql.NullString
		err := rows.Scan(&ec.Code, &ec.ScientificName, &enName, &itName, &ec.EppoType)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		ec.EnglishName = enName.String
		ec.ItalianName = itName.String
		list = append(list, ec)
	}

	writeJSON(w, http.StatusOK, list)
}

// HandleEPPOCount returns the total number of EPPO codes registered in the database
func HandleEPPOCount(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM eppo_codes").Scan(&count)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]int{"count": count})
}

// HandleEPPOImport handles importing EPPO crop codes from an XML file
func HandleEPPOImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	authUser, ok := GetUserFromContext(r)
	if !ok || authUser.Role != "admin" {
		writeError(w, http.StatusForbidden, "Forbidden: Only administrators can import EPPO codes")
		return
	}

	// Limit request body to 150MB to prevent DoS via unbounded stream
	r.Body = http.MaxBytesReader(w, r.Body, 150<<20)
	err := r.ParseMultipartForm(150 << 20) // #nosec G120 - bounded by http.MaxBytesReader
	if err != nil {
		writeError(w, http.StatusBadRequest, "Failed to parse multipart form. File might be too large (max 150MB)")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "Missing 'file' field in multipart form")
		return
	}
	defer file.Close()

	if !strings.HasSuffix(strings.ToLower(header.Filename), ".xml") {
		writeError(w, http.StatusBadRequest, "Only .xml files are supported")
		return
	}

	// Salviamo l'upload temporaneamente su disco
	tempFile, err := os.CreateTemp("", "eppo-upload-*.xml")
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

	// Reset puntatore di lettura
	_, _ = tempFile.Seek(0, 0)

	// Eseguiamo l'importazione
	count, err := importer.ImportEPPOCodesFromXML(tempFile.Name())
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("EPPO XML parsing/import failed: %v", err))
		return
	}

	// Salviamo i metadati dell'importazione
	_, _ = database.DB.Exec(`
		INSERT INTO import_metadata (key, value, updated_at)
		VALUES ('last_eppo_import_filename', $1, CURRENT_TIMESTAMP)
		ON CONFLICT (key) DO UPDATE SET
			value = EXCLUDED.value,
			updated_at = EXCLUDED.updated_at
	`, header.Filename)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"count":   count,
		"message": fmt.Sprintf("Successfully imported %d active EPPO codes from uploaded XML file!", count),
	})
}

// HandleEPPOMetadata retrieves last imported EPPO XML filename and timestamp
func HandleEPPOMetadata(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var filename string
	var updatedAt time.Time
	err := database.DB.QueryRow("SELECT value, updated_at FROM import_metadata WHERE key = 'last_eppo_import_filename'").Scan(&filename, &updatedAt)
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

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"filename":   filename,
		"updated_at": updatedAt.Local().Format("2006-01-02 15:04:05"),
	})
}

