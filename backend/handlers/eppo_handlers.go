package handlers

import (
	"database/sql"
	"net/http"
	"strings"

	"agrireg/backend/database"
	"agrireg/backend/models"
)

// HandleEPPOCodes provides lookup and autocomplete for EPPO crop codes
func HandleEPPOCodes(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	searchQuery := r.URL.Query().Get("q")
	searchQuery = strings.TrimSpace(searchQuery)

	var rows *sql.Rows
	var err error

	if searchQuery != "" {
		likePattern := "%" + searchQuery + "%"
		rows, err = db.Query(`
			SELECT code, scientific_name, english_name, italian_name 
			FROM eppo_codes
			WHERE code ILIKE $1 
			   OR scientific_name ILIKE $1 
			   OR english_name ILIKE $1 
			   OR italian_name ILIKE $1
			ORDER BY scientific_name ASC
			LIMIT 50
		`, likePattern)
	} else {
		rows, err = db.Query(`
			SELECT code, scientific_name, english_name, italian_name 
			FROM eppo_codes
			ORDER BY scientific_name ASC
			LIMIT 50
		`)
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
		err := rows.Scan(&ec.Code, &ec.ScientificName, &enName, &itName)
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
