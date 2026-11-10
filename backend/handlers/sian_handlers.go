package handlers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"agrireg/backend/database"
	"agrireg/backend/models"

	"github.com/dslipak/pdf"
)

// HandleSIANImportPDF handles POST /api/v1/sian/import-pdf
func HandleSIANImportPDF(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	authUser, ok := GetUserFromContext(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Unauthorized: missing token")
		return
	}

	if authUser.Role == "read_only" {
		writeError(w, http.StatusForbidden, "Forbidden: Users in read-only mode cannot import SIAN documents")
		return
	}

	// Limit request body to 10MB to prevent DoS via unbounded stream
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20)
	err := r.ParseMultipartForm(10 << 20) // #nosec G120 - bounded by http.MaxBytesReader
	if err != nil {
		writeError(w, http.StatusBadRequest, "File too large or failed to parse form: "+err.Error())
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "Missing file parameter")
		return
	}
	defer file.Close()

	// Read file bytes
	var buf bytes.Buffer
	_, err = io.Copy(&buf, file)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to read file: "+err.Error())
		return
	}
	fileBytes := buf.Bytes()

	// Extract text from PDF
	pdfText, err := extractTextFromPDF(fileBytes)
	if err != nil {
		log.Printf("PDF parsing error: %v", err)
		writeError(w, http.StatusUnprocessableEntity, "Failed to parse PDF text (is it a scanned PDF?): "+err.Error())
		return
	}

	// Parse SIAN data from text
	parsedData := parseSIANText(pdfText)
	parsedData.Filename = header.Filename
	parsedData.FileSize = int64(len(fileBytes))
	parsedData.ImportedBy = authUser.UserID

	writeJSON(w, http.StatusOK, parsedData)
}

// SIANPreviewResponse represents the preview of parsed SIAN data
type SIANPreviewResponse struct {
	Filename            string             `json:"filename"`
	FileSize            int64              `json:"file_size"`
	ImportedBy          string             `json:"imported_by"`
	CompanyName         string             `json:"company_name"`
	VatNumber           string             `json:"vat_number"`
	TaxCode             string             `json:"tax_code"` // CUAA
	LegalRepresentative string             `json:"legal_representative"`
	PacIban             string             `json:"pac_iban"`
	Plots               []models.Plot      `json:"plots"`
	Crops               []models.PlotCrop  `json:"crops"`
	Tractors            []models.Tractor   `json:"tractors"`
}

func extractTextFromPDF(fileBytes []byte) (string, error) {
	reader, err := pdf.NewReader(bytes.NewReader(fileBytes), int64(len(fileBytes)))
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	b, err := reader.GetPlainText()
	if err != nil {
		return "", err
	}
	_, err = buf.ReadFrom(b)
	return buf.String(), nil
}

func parseSIANText(text string) SIANPreviewResponse {
	var resp SIANPreviewResponse
	resp.Plots = []models.Plot{}
	resp.Crops = []models.PlotCrop{}
	resp.Tractors = []models.Tractor{}

	// Rimuoviamo gli a capo e normalizziamo i doppi spazi in uno spazio singolo per lavorare su una stringa lineare pulita
	textClean := regexp.MustCompile(`\s+`).ReplaceAllString(text, " ")

	// 1. CUAA
	cuaaRegex := regexp.MustCompile(`(?i)(?:cuaa|codice\s+fiscale|c\.f\.)\s*[:\-\s]?\s*([a-z0-9]{11,16})`)
	if match := cuaaRegex.FindStringSubmatch(textClean); len(match) > 1 {
		resp.TaxCode = strings.ToUpper(match[1])
	}

	// 2. Partita IVA
	vatRegex := regexp.MustCompile(`(?i)(?:partita\s+iva|p\.?\s*iva)\s*[:\-\s]?\s*(\d{11})`)
	if match := vatRegex.FindStringSubmatch(textClean); len(match) > 1 {
		resp.VatNumber = match[1]
	}

	// 3. Ragione Sociale
	companyRegex := regexp.MustCompile(`(?i)(?:ragione\s+sociale|denominazione(?:\s+impresa)?)\s*[:\-\s]?\s*([^:]{3,60}?)(?:\s*(?:Codice|Partita|CUAA|Sede|Legal|VIA|Stato)|$)`)
	if match := companyRegex.FindStringSubmatch(textClean); len(match) > 1 {
		resp.CompanyName = strings.TrimSpace(match[1])
	}

	// 4. Rappresentante Legale
	repRegex := regexp.MustCompile(`(?i)(?:titolare|rappresentante(?:\s+legale)?|legale\s+rappresentante)\s*[:\-\s]?\s*([a-z\s'\-]{3,30})`)
	if match := repRegex.FindStringSubmatch(textClean); len(match) > 1 {
		resp.LegalRepresentative = strings.TrimSpace(match[1])
	}

	// 5. IBAN
	ibanRegex := regexp.MustCompile(`(?i)\b(it\d{2}[a-z]\d{22})\b`)
	if match := ibanRegex.FindStringSubmatch(textClean); len(match) > 1 {
		resp.PacIban = strings.ToUpper(match[1])
	}

	// --- PARSING TERRENI CATASTALI (PLOTS) ---
	plotRegex1 := regexp.MustCompile(`(?i)(?:foglio|fg\.?)\s*(\d+)\s*(?:,\s*)?(?:particella|part\.?|mappale|p\.lla)\s*[:\-\s]?\s*(\d+)`)
	plotRegex2 := regexp.MustCompile(`(?i)(?:mappale|particella)\s+(\d{1,3})\s*/\s*(\d{1,5})`)
	plotRegex3 := regexp.MustCompile(`\b(\d{1,3})\s*/\s*(\d{1,5})\b`)

	type PlotMatch struct {
		sheet  string
		parcel string
		index  int
	}
	plotMatches := []PlotMatch{}
	plotKeys := make(map[string]bool)

	// Trova tutti i match delle particelle nel testo
	findMatches := func(re *regexp.Regexp) {
		idxMatches := re.FindAllStringSubmatchIndex(textClean, -1)
		for _, m := range idxMatches {
			matchText := textClean[m[0]:m[1]]
			sub := re.FindStringSubmatch(matchText)
			if len(sub) > 2 {
				sheet := sub[1]
				parcel := sub[2]
				key := fmt.Sprintf("%s-%s", sheet, parcel)
				if !plotKeys[key] {
					plotKeys[key] = true
					plotMatches = append(plotMatches, PlotMatch{sheet, parcel, m[0]})
				}
			}
		}
	}

	findMatches(plotRegex1)
	findMatches(plotRegex2)
	
	// Eseguiamo la regex 3 solo se non conflitta con date
	idxMatches3 := plotRegex3.FindAllStringSubmatchIndex(textClean, -1)
	for _, m := range idxMatches3 {
		isDate := false
		if m[0] >= 3 && m[1] <= len(textClean)-5 {
			around := textClean[m[0]-3 : m[1]+5]
			if regexp.MustCompile(`\d{2}/\d{2}/\d{4}`).MatchString(around) {
				isDate = true
			}
		}
		if !isDate {
			matchText := textClean[m[0]:m[1]]
			sub := plotRegex3.FindStringSubmatch(matchText)
			if len(sub) > 2 {
				sheet := sub[1]
				parcel := sub[2]
				key := fmt.Sprintf("%s-%s", sheet, parcel)
				if !plotKeys[key] {
					plotKeys[key] = true
					plotMatches = append(plotMatches, PlotMatch{sheet, parcel, m[0]})
				}
			}
		}
	}

	// Ordiniamo i match dei terreni per il loro indice di posizione nel testo
	for i := 0; i < len(plotMatches); i++ {
		for j := i + 1; j < len(plotMatches); j++ {
			if plotMatches[i].index > plotMatches[j].index {
				plotMatches[i], plotMatches[j] = plotMatches[j], plotMatches[i]
			}
		}
	}

	// Troviamo l'indice in cui inizia la sezione UMA per limitare l'ultimo terreno
	umaIndex := strings.Index(strings.ToUpper(textClean), "UMA")
	if umaIndex == -1 {
		umaIndex = strings.Index(strings.ToUpper(textClean), "MACCHINE")
	}
	if umaIndex == -1 {
		umaIndex = len(textClean)
	}

	// Eseguiamo il partizionamento posizionale dei terreni
	for i, pm := range plotMatches {
		startIdx := pm.index
		endIdx := umaIndex
		if i+1 < len(plotMatches) {
			endIdx = plotMatches[i+1].index
		}
		if endIdx-startIdx > 300 {
			endIdx = startIdx + 300
		}
		if endIdx > len(textClean) {
			endIdx = len(textClean)
		}

		windowText := textClean[startIdx:endIdx]
		plot := models.Plot{
			Name:            fmt.Sprintf("Particella Fg. %s Part. %s", pm.sheet, pm.parcel),
			Municipality:    "Greve in Chianti",
			CadastralSheet:  pm.sheet,
			CadastralParcel: pm.parcel,
			AreaHectares:    0.1,
			PossessionType:  "Proprietà",
		}

		parsePlotDetails(windowText, &plot)
		resp.Plots = append(resp.Plots, plot)
	}

	// --- PARSING MACCHINARI (TRACTORS) ---
	targaRegex := regexp.MustCompile(`(?i)\b([a-z]{2}\d{3}[a-z]{1,2})\b|\b([a-z]{2}\d{4,5})\b`)
	serialRegex := regexp.MustCompile(`(?i)(?:telaio|n\.\s*ser|serial|matricola)\s*[:\-\s]?\s*([a-z0-9]{5,20})\b`)
	targaMatches := targaRegex.FindAllStringSubmatchIndex(textClean, -1)
	
	type TractorMatch struct {
		plate string
		index int
	}
	tractorMatches := []TractorMatch{}
	tractorPlates := make(map[string]bool)

	for _, tm := range targaMatches {
		plate := strings.ToUpper(textClean[tm[0]:tm[1]])
		if !tractorPlates[plate] {
			tractorPlates[plate] = true
			tractorMatches = append(tractorMatches, TractorMatch{plate, tm[0]})
		}
	}

	// Ordiniamo per indice
	for i := 0; i < len(tractorMatches); i++ {
		for j := i + 1; j < len(tractorMatches); j++ {
			if tractorMatches[i].index > tractorMatches[j].index {
				tractorMatches[i], tractorMatches[j] = tractorMatches[j], tractorMatches[i]
			}
		}
	}

	for i, tm := range tractorMatches {
		startIdx := umaIndex
		if i > 0 {
			startIdx = (tractorMatches[i-1].index + tm.index) / 2
		}
		if tm.index-startIdx > 150 {
			startIdx = tm.index - 150
		}

		endIdx := len(textClean)
		if i+1 < len(tractorMatches) {
			endIdx = (tm.index + tractorMatches[i+1].index) / 2
		}
		if endIdx-tm.index > 100 {
			endIdx = tm.index + 100
		}

		if startIdx < 0 {
			startIdx = 0
		}
		if endIdx > len(textClean) {
			endIdx = len(textClean)
		}

		windowText := textClean[startIdx:endIdx]
		tractor := models.Tractor{
			Brand:        "Trattore Importato UMA",
			Model:        "Modello UMA",
			LicensePlate: tm.plate,
			Status:       "Attivo",
		}

		parseTractorDetails(windowText, &tractor, serialRegex)
		saveTractor(&resp, &tractor)
	}

	// Deduplicate and filter parsed results
	if len(resp.Plots) > 0 {
		resp.Plots = resp.Plots[:min(len(resp.Plots), 100)] // cap at 100 to avoid UI overflow
	}

	return resp
}

func parsePlotDetails(line string, plot *models.Plot) {
	lineUpper := strings.ToUpper(line)

	areaRegex := regexp.MustCompile(`(?i)(?:superficie|superficie\s+catastale|sup\.?)\s*[:\-\s]?\s*(\d+[\.,]\d{2,4})\s*(?:ha)?`)
	mqRegex := regexp.MustCompile(`\b(\d{3,6})\s*mq\b`)
	genericDecRegex := regexp.MustCompile(`\b(\d+[\.,]\d{4})\b`)

	if ma := areaRegex.FindStringSubmatch(line); len(ma) > 1 {
		valStr := strings.ReplaceAll(ma[1], ",", ".")
		ha, err := strconv.ParseFloat(valStr, 64)
		if err == nil && ha > 0 {
			plot.AreaHectares = ha
		}
	} else if ma := mqRegex.FindStringSubmatch(line); len(ma) > 1 {
		mq, err := strconv.ParseFloat(ma[1], 64)
		if err == nil && mq > 0 {
			plot.AreaHectares = mq / 10000.0
		}
	} else if ma := genericDecRegex.FindStringSubmatch(line); len(ma) > 0 {
		valStr := strings.ReplaceAll(ma[0], ",", ".")
		ha, err := strconv.ParseFloat(valStr, 64)
		if err == nil && ha > 0 {
			plot.AreaHectares = ha
		}
	}

	if strings.Contains(lineUpper, "AFFITTO") {
		plot.PossessionType = "Affitto"
	} else if strings.Contains(lineUpper, "COMODATO") {
		plot.PossessionType = "Comodato"
	} else if strings.Contains(lineUpper, "USUFRUTTO") {
		plot.PossessionType = "Usufrutto"
	} else if strings.Contains(lineUpper, "PROPRIETA") {
		plot.PossessionType = "Proprietà"
	}

	contractRegRegex := regexp.MustCompile(`(?i)(?:registrazione\s+contratto|contratto)\s*[:\-\s]?\s*([a-z0-9\s°\.N\/]{4,40}?\b\d{4}|\bN\.\s*\d+[^\n\r,]{2,30})`)
	if ma := contractRegRegex.FindStringSubmatch(line); len(ma) > 1 {
		plot.ContractRegistrationNumber = strings.TrimSpace(ma[1])
	}

	dateRegex := regexp.MustCompile(`\b(\d{2}/\d{2}/\d{4})\b`)
	dateMatches := dateRegex.FindAllString(line, -1)
	if len(dateMatches) > 0 {
		dParts := strings.Split(dateMatches[0], "/")
		if len(dParts) == 3 {
			plot.ContractStartDate = fmt.Sprintf("%s-%s-%s", dParts[2], dParts[1], dParts[0])
			t, err := time.Parse("2006-01-02", plot.ContractStartDate)
			if err == nil {
				plot.ContractEndDate = t.AddDate(5, 0, 0).Format("2006-01-02")
			}
		}
	}

	munRegex := regexp.MustCompile(`(?i)(?:comune\s+di|nel\s+comune\s+di)\s*([a-z\s'\-]+?)(?:\s*(?:\(|Fg|Foglio|Mappale|$))`)
	if ma := munRegex.FindStringSubmatch(line); len(ma) > 1 {
		plot.Municipality = strings.TrimSpace(ma[1])
	}
}

func parseTractorDetails(line string, tractor *models.Tractor, serialRegex *regexp.Regexp) {
	lineUpper := strings.ToUpper(line)

	brands := []string{"FIAT", "NEW HOLLAND", "JOHN DEERE", "LANDINI", "SAME", "GOLDONI", "KUBOTA", "FENDT", "DEUTZ", "MASSEY FERGUSON", "VALTRA", "CARRARO"}
	for _, b := range brands {
		if strings.Contains(lineUpper, b) {
			tractor.Brand = b
			
			brandIndex := strings.Index(lineUpper, b)
			if brandIndex != -1 {
				afterBrand := line[brandIndex+len(b):]
				words := strings.Fields(afterBrand)
				if len(words) > 0 {
					cleanedMod := strings.Trim(words[0], ",.:;-")
					if len(cleanedMod) > 1 && !regexp.MustCompile(`^\d+$`).MatchString(cleanedMod) {
						tractor.Model = cleanedMod
					} else if len(words) > 1 {
						tractor.Model = strings.Trim(words[1], ",.:;-")
					}
				}
			}
			break
		}
	}

	if sm := serialRegex.FindStringSubmatch(line); len(sm) > 1 {
		tractor.SerialNumber = strings.ToUpper(sm[1])
	}
}

func saveTractor(resp *SIANPreviewResponse, tractor *models.Tractor) {
	for _, t := range resp.Tractors {
		if t.LicensePlate == tractor.LicensePlate && tractor.LicensePlate != "" {
			return
		}
	}
	resp.Tractors = append(resp.Tractors, *tractor)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// SIANConfirmSyncRequest payload for confirming sync
type SIANConfirmSyncRequest struct {
	FarmID      string           `json:"farm_id" binding:"required"`
	CompanyName string           `json:"company_name"`
	VatNumber   string           `json:"vat_number"`
	TaxCode     string           `json:"tax_code"`
	LegalRep    string           `json:"legal_representative"`
	PacIban     string           `json:"pac_iban"`
	Plots       []models.Plot    `json:"plots"`
	Tractors    []models.Tractor `json:"tractors"`
	Filename    string           `json:"filename"`
	FileSize    int64            `json:"file_size"`
	PdfFilePath string           `json:"pdf_file_path"`
}

// HandleSIANConfirmSync handles POST /api/v1/sian/confirm-sync
func HandleSIANConfirmSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	authUser, ok := GetUserFromContext(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Unauthorized: missing token")
		return
	}

	if authUser.Role == "read_only" {
		writeError(w, http.StatusForbidden, "Forbidden: Users in read-only mode cannot import SIAN documents")
		return
	}

	var req SIANConfirmSyncRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.FarmID == "" {
		writeError(w, http.StatusBadRequest, "Missing farm_id parameter")
		return
	}

	// Verify write access to farm
	_, err := checkFarmAccess(r, req.FarmID, []string{"admin", "owner"})
	if err != nil {
		writeError(w, http.StatusForbidden, "Forbidden: insufficient permissions: "+err.Error())
		return
	}

	db := database.DB
	tx, err := db.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to start transaction: "+err.Error())
		return
	}
	defer tx.Rollback()

	// 1. Update Farm details with SIAN metadata
	_, err = tx.Exec(`
		UPDATE farms 
		SET sian_status = 'validato',
		    sian_last_sync = NOW(),
		    pac_iban = $1,
		    legal_representative = $2,
		    rea_number = COALESCE(NULLIF(rea_number, ''), $3)
		WHERE id = $4
	`, req.PacIban, req.LegalRep, "", req.FarmID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to update farm SIAN details: "+err.Error())
		return
	}

	// 2. Synchronize Plots
	plotsSynced := 0
	for _, p := range req.Plots {
		// Check if plot already exists in this farm by sheet/parcel
		var existingID string
		err = tx.QueryRow(`
			SELECT id FROM plots 
			WHERE farm_id = $1 AND cadastral_sheet = $2 AND cadastral_parcel = $3
		`, req.FarmID, p.CadastralSheet, p.CadastralParcel).Scan(&existingID)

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

		if err == sql.ErrNoRows {
			// Insert new plot
			var newPlotID string
			err = tx.QueryRow(`
				INSERT INTO plots (farm_id, gsaa_code, name, municipality, cadastral_sheet, cadastral_parcel, area_hectares, possession_type, contract_registration_number, contract_start_date, contract_end_date)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
				RETURNING id
			`, req.FarmID, p.GsaaCode, p.Name, p.Municipality, p.CadastralSheet, p.CadastralParcel, p.AreaHectares, p.PossessionType, p.ContractRegistrationNumber, contractStart, contractEnd).Scan(&newPlotID)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "Failed to insert plot: "+err.Error())
				return
			}
			plotsSynced++
		} else if err == nil {
			// Update existing plot
			_, err = tx.Exec(`
				UPDATE plots 
				SET area_hectares = $1,
				    possession_type = $2,
				    contract_registration_number = $3,
				    contract_start_date = $4,
				    contract_end_date = $5
				WHERE id = $6
			`, p.AreaHectares, p.PossessionType, p.ContractRegistrationNumber, contractStart, contractEnd, existingID)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "Failed to update plot: "+err.Error())
				return
			}
			plotsSynced++
		} else {
			writeError(w, http.StatusInternalServerError, "Failed to check existing plot: "+err.Error())
			return
		}
	}

	// 3. Synchronize Tractors
	tractorsSynced := 0
	for _, t := range req.Tractors {
		var existingID string
		if t.LicensePlate != "" {
			err = tx.QueryRow(`
				SELECT id FROM tractors 
				WHERE farm_id = $1 AND license_plate = $2
			`, req.FarmID, t.LicensePlate).Scan(&existingID)
		} else if t.SerialNumber != "" {
			err = tx.QueryRow(`
				SELECT id FROM tractors 
				WHERE farm_id = $1 AND serial_number = $2
			`, req.FarmID, t.SerialNumber).Scan(&existingID)
		} else {
			err = sql.ErrNoRows // no unique identifier, insert it
		}

		if err == sql.ErrNoRows {
			// Insert new tractor
			_, err = tx.Exec(`
				INSERT INTO tractors (farm_id, brand, model, license_plate, serial_number, status)
				VALUES ($1, $2, $3, $4, $5, $6)
			`, req.FarmID, t.Brand, t.Model, t.LicensePlate, t.SerialNumber, t.Status)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "Failed to insert tractor: "+err.Error())
				return
			}
			tractorsSynced++
		} else if err == nil {
			// Update existing tractor info
			_, err = tx.Exec(`
				UPDATE tractors 
				SET brand = $1, model = $2, serial_number = COALESCE(NULLIF($3, ''), serial_number)
				WHERE id = $4
			`, t.Brand, t.Model, t.SerialNumber, existingID)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "Failed to update tractor: "+err.Error())
				return
			}
			tractorsSynced++
		}
	}

	// 4. Create import audit record
	_, err = tx.Exec(`
		INSERT INTO sian_imports (farm_id, imported_by, filename, file_size, parsed_plots_count, parsed_tractors_count, pdf_file_path)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, req.FarmID, authUser.UserID, req.Filename, req.FileSize, plotsSynced, tractorsSynced, req.PdfFilePath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to log SIAN import audit: "+err.Error())
		return
	}

	err = tx.Commit()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to commit transaction: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success":          true,
		"plots_synced":     plotsSynced,
		"tractors_synced":  tractorsSynced,
		"sian_last_sync":   time.Now().Format("2006-01-02 15:04:05"),
	})
}

// HandleSIANListImports handles GET /api/v1/sian/imports
func HandleSIANListImports(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	_, ok := GetUserFromContext(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Unauthorized: missing token")
		return
	}

	farmID := r.URL.Query().Get("farm_id")
	if farmID == "" {
		writeError(w, http.StatusBadRequest, "Missing farm_id parameter")
		return
	}

	// Verify read access
	_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator", "read_only"})
	if err != nil {
		writeError(w, http.StatusForbidden, "Forbidden: insufficient permissions: "+err.Error())
		return
	}

	db := database.DB
	rows, err := db.Query(`
		SELECT id, farm_id, imported_by, filename, file_size, parsed_plots_count, parsed_tractors_count, pdf_file_path, created_at 
		FROM sian_imports 
		WHERE farm_id = $1
		ORDER BY created_at DESC
	`, farmID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to fetch SIAN imports: "+err.Error())
		return
	}
	defer rows.Close()

	imports := []models.SianImport{}
	for rows.Next() {
		var imp models.SianImport
		var pdfPath sql.NullString
		err := rows.Scan(&imp.ID, &imp.FarmID, &imp.ImportedBy, &imp.Filename, &imp.FileSize, &imp.ParsedPlotsCount, &imp.ParsedTractorsCount, &pdfPath, &imp.CreatedAt)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if pdfPath.Valid {
			imp.PdfFilePath = pdfPath.String
		}
		imports = append(imports, imp)
	}

	writeJSON(w, http.StatusOK, imports)
}

// GSAADichiarazione matches the SIAN Geospatial Aid Application XML Root
type GSAADichiarazione struct {
	XMLName       xml.Name     `xml:"gsaa:DichiarazioneGSAA"`
	XmlnsGsaa     string       `xml:"xmlns:gsaa,attr"`
	XmlnsXsi      string       `xml:"xmlns:xsi,attr"`
	Azienda       GSAAAzienda  `xml:"gsaa:Azienda"`
	LottiCondotti []GSAALotto  `xml:"gsaa:LottiCondotti>gsaa:Lotto"`
}

type GSAAAzienda struct {
	CUAA           string `xml:"gsaa:CUAA"`
	PartitaIVA     string `xml:"gsaa:PartitaIVA"`
	RagioneSociale string `xml:"gsaa:RagioneSociale"`
}

type GSAALotto struct {
	CodiceGSAA        string                `xml:"gsaa:CodiceGSAA"`
	DatiCatastali     GSAADatiCatastali     `xml:"gsaa:DatiCatastali"`
	Superficie        int64                 `xml:"gsaa:Superficie"` // in mq
	TitoloConduzione  string                `xml:"gsaa:TitoloConduzione"`
	DettagliContratto GSAADettagliContratto `xml:"gsaa:DettagliContratto"`
}

type GSAADatiCatastali struct {
	Comune     string `xml:"gsaa:Comune"`
	Foglio     string `xml:"gsaa:Foglio"`
	Particella string `xml:"gsaa:Particella"`
}

type GSAADettagliContratto struct {
	NumeroRegistrazione string `xml:"gsaa:NumeroRegistrazione"`
	DataInizio          string `xml:"gsaa:DataInizio"`
	DataFine            string `xml:"gsaa:DataFine"`
}

// HandleSIANExportGSAA handles GET /api/v1/sian/export/gsaa
func HandleSIANExportGSAA(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	_, ok := GetUserFromContext(r)
	if !ok {
		w.Header().Set("Content-Type", "application/json")
		writeError(w, http.StatusUnauthorized, "Unauthorized: missing token")
		return
	}

	farmID := r.URL.Query().Get("farm_id")
	if farmID == "" {
		w.Header().Set("Content-Type", "application/json")
		writeError(w, http.StatusBadRequest, "Missing farm_id parameter")
		return
	}

	// Verify read access
	_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator", "read_only"})
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		writeError(w, http.StatusForbidden, "Forbidden: insufficient permissions: "+err.Error())
		return
	}

	db := database.DB

	// 1. Fetch Farm Details
	var farm models.Farm
	var taxCode, reaNum, pacIban, legalRep, address, municipality, province, zip sql.NullString
	err = db.QueryRow(`
		SELECT id, company_name, vat_number, tax_code, rea_number, pac_iban, legal_representative, address, municipality, province, postal_code
		FROM farms
		WHERE id = $1
	`, farmID).Scan(&farm.ID, &farm.CompanyName, &farm.VatNumber, &taxCode, &reaNum, &pacIban, &legalRep, &address, &municipality, &province, &zip)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		writeError(w, http.StatusInternalServerError, "Failed to retrieve farm details: "+err.Error())
		return
	}
	farm.TaxCode = taxCode.String
	farm.PacIban = pacIban.String
	farm.LegalRepresentative = legalRep.String

	// 2. Fetch Plots (Lotti)
	rows, err := db.Query(`
		SELECT id, name, gsaa_code, municipality, cadastral_sheet, cadastral_parcel, area_hectares, possession_type, contract_registration_number, contract_start_date, contract_end_date
		FROM plots
		WHERE farm_id = $1
		ORDER BY cadastral_sheet, cadastral_parcel
	`, farmID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		writeError(w, http.StatusInternalServerError, "Failed to fetch plots: "+err.Error())
		return
	}
	defer rows.Close()

	var xmlLotti []GSAALotto
	for rows.Next() {
		var p models.Plot
		var gsaa, poss, reg, start, end sql.NullString
		err := rows.Scan(&p.ID, &p.Name, &gsaa, &p.Municipality, &p.CadastralSheet, &p.CadastralParcel, &p.AreaHectares, &poss, &reg, &start, &end)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			writeError(w, http.StatusInternalServerError, "Failed to scan plot: "+err.Error())
			return
		}

		p.GsaaCode = gsaa.String
		p.PossessionType = poss.String
		p.ContractRegistrationNumber = reg.String
		p.ContractStartDate = start.String
		p.ContractEndDate = end.String

		// Se non ha codice GSAA, ne creiamo uno fittizio
		codGsaa := p.GsaaCode
		if codGsaa == "" {
			codGsaa = fmt.Sprintf("GSAA-LOT-%s-%s", p.CadastralSheet, p.CadastralParcel)
		}

		// Convertiamo l'area da ettari a metri quadri arrotondando all'intero
		mq := int64(p.AreaHectares * 10000.0)

		// Sanatizziamo il titolo di possesso per l'XML
		titolo := p.PossessionType
		if titolo == "" {
			titolo = "Proprietà"
		}
		// Rimuoviamo accenti o caratteri speciali comuni
		titolo = strings.ReplaceAll(titolo, "à", "a")

		lotto := GSAALotto{
			CodiceGSAA: codGsaa,
			DatiCatastali: GSAADatiCatastali{
				Comune:     p.Municipality,
				Foglio:     p.CadastralSheet,
				Particella: p.CadastralParcel,
			},
			Superficie:       mq,
			TitoloConduzione: titolo,
			DettagliContratto: GSAADettagliContratto{
				NumeroRegistrazione: p.ContractRegistrationNumber,
				DataInizio:          p.ContractStartDate,
				DataFine:            p.ContractEndDate,
			},
		}
		xmlLotti = append(xmlLotti, lotto)
	}

	// 3. Assemble GSAA Declaration
	declaration := GSAADichiarazione{
		XmlnsGsaa:     "http://www.sian.it/schema/gsaa",
		XmlnsXsi:      "http://www.w3.org/2001/XMLSchema-instance",
		Azienda: GSAAAzienda{
			CUAA:           farm.TaxCode,
			PartitaIVA:     farm.VatNumber,
			RagioneSociale: farm.CompanyName,
		},
		LottiCondotti: xmlLotti,
	}

	// 4. Marshal XML
	xmlData, err := xml.MarshalIndent(declaration, "", "  ")
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		writeError(w, http.StatusInternalServerError, "Failed to generate XML: "+err.Error())
		return
	}

	// 5. Output response
	filename := fmt.Sprintf("GSAA_Export_%s_%s.xml", farm.TaxCode, time.Now().Format("20060102"))
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)
	
	_, _ = w.Write([]byte(xml.Header))
	_, _ = w.Write(xmlData)
}
