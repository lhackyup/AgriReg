package importer

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"agrireg/backend/database"
)

// ValidateDownloadURL verifies that the requested URL is a valid, secure HTTPS endpoint
// originating from trusted public domains (whitelist) and prevents SSRF to local/internal network resources.
func ValidateDownloadURL(rawURL string) (*url.URL, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return nil, fmt.Errorf("URL cannot be empty")
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL format: %w", err)
	}

	// 1. Enforce HTTPS only (no file://, gopher://, http://)
	if parsed.Scheme != "https" {
		return nil, fmt.Errorf("insecure scheme '%s': only HTTPS URLs are allowed", parsed.Scheme)
	}

	// 2. Validate hostname
	hostname := strings.ToLower(parsed.Hostname())
	if hostname == "" {
		return nil, fmt.Errorf("URL hostname cannot be empty")
	}

	// Check against private/loopback/cloud-metadata addresses
	if hostname == "localhost" || strings.HasPrefix(hostname, "127.") ||
		hostname == "169.254.169.254" || strings.HasPrefix(hostname, "10.") ||
		strings.HasPrefix(hostname, "192.168.") || strings.HasPrefix(hostname, "172.") ||
		strings.HasSuffix(hostname, ".local") || strings.HasSuffix(hostname, ".internal") {
		return nil, fmt.Errorf("access to internal or loopback network addresses is strictly forbidden")
	}

	// Whitelist of allowed trusted source domains
	allowedSuffixes := []string{
		"dati.salute.gov.it",
		"salute.gov.it",
		"data.eppo.int",
		"eppo.int",
		"github.com",
		"githubusercontent.com",
	}

	isAllowed := false
	for _, domain := range allowedSuffixes {
		if hostname == domain || strings.HasSuffix(hostname, "."+domain) {
			isAllowed = true
			break
		}
	}

	if !isAllowed {
		return nil, fmt.Errorf("domain '%s' is not in the whitelist of trusted dataset repositories (*.salute.gov.it, *.eppo.int)", hostname)
	}

	return parsed, nil
}

// FetchLatestPesticidesURL scrapes the dataset landing page to find the latest CSV download URL
func FetchLatestPesticidesURL() (string, error) {
	log.Println("Fetching latest pesticides dataset URL from dati.salute.gov.it via curl...")

	// Eseguiamo curl per scaricare il contenuto della pagina in memoria bypassando i controlli TLS/JA3
	cmd := exec.Command("curl", "-sSL", "--proto", "=https", "-A", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36", "--", "https://www.dati.salute.gov.it/dataset/fitosanitari.jsp") // #nosec G204 - static trusted target
	bodyBytes, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to fetch dataset page via curl: %w", err)
	}

	bodyStr := string(bodyBytes)
	
	// Find substring like "/sites/default/files/opendata/PROD_FTS_6_" and ends with ".csv"
	startIdx := strings.Index(bodyStr, "/sites/default/files/opendata/PROD_FTS_6_")
	if startIdx == -1 {
		return "", fmt.Errorf("could not find CSV file link prefix in page body")
	}

	// Read until quote or end of attribute
	subStr := bodyStr[startIdx:]
	endIdx := strings.Index(subStr, ".csv")
	if endIdx == -1 {
		return "", fmt.Errorf("could not find .csv extension after prefix")
	}

	relativePath := subStr[:endIdx+4] // include ".csv"
	fullURL := "https://www.dati.salute.gov.it" + relativePath
	
	log.Printf("Found latest Ministry CSV URL: %s", fullURL)
	return fullURL, nil
}

// ParseFlexibleDate parses dates from Italian Ministry CSV ("DD/MM/YYYY") or standard ISO ("YYYY-MM-DD")
func ParseFlexibleDate(val string) (*time.Time, error) {
	val = strings.TrimSpace(val)
	if val == "" || val == "-" || val == "NULL" {
		return nil, nil
	}
	
	// Try DD/MM/YYYY (Italian format)
	if strings.Contains(val, "/") {
		t, err := time.Parse("02/01/2006", val)
		if err == nil {
			return &t, nil
		}
	}
	
	// Try YYYY-MM-DD
	if strings.Contains(val, "-") {
		t, err := time.Parse("2006-01-02", val)
		if err == nil {
			return &t, nil
		}
	}
	
	return nil, fmt.Errorf("unknown date format: %s", val)
}

// ImportPesticidesFromCSV parses a CSV file and inserts/updates records in the pesticides table.
// Supports both English mock CSV and Italian Ministry of Health CSV formats.
func ImportPesticidesFromCSV(filePath string) (int, error) {
	cleanPath := filepath.Clean(filePath)
	file, err := os.Open(cleanPath) // #nosec G304 - internal administrative batch import file
	if err != nil {
		return 0, fmt.Errorf("could not open CSV file: %w", err)
	}
	defer file.Close()

	// Read first line to detect separator
	var firstLine string
	var buf [500]byte
	n, _ := file.Read(buf[:])
	if n > 0 {
		firstLine = string(buf[:n])
	}
	_, _ = file.Seek(0, 0) // Reset read pointer

	comma := ','
	if strings.Contains(firstLine, ";") {
		comma = ';'
	}

	reader := csv.NewReader(file)
	reader.Comma = comma
	reader.LazyQuotes = true // Handle unescaped quotes in commercial names

	// Read headers
	headers, err := reader.Read()
	if err != nil {
		return 0, fmt.Errorf("failed to read CSV headers: %w", err)
	}

	headerMap := make(map[string]int)
	for i, h := range headers {
		headerMap[strings.ToLower(strings.TrimSpace(h))] = i
	}

	// Dynamic mapping of headers (handles English mock and Italian Ministry formats)
	regNumIdx := -1
	if idx, exists := headerMap["registration_number"]; exists {
		regNumIdx = idx
	} else if idx, exists := headerMap["num_registrazione"]; exists {
		regNumIdx = idx
	}

	commNameIdx := -1
	if idx, exists := headerMap["commercial_name"]; exists {
		commNameIdx = idx
	} else if idx, exists := headerMap["denominazione_prodotto"]; exists {
		commNameIdx = idx
	}

	activeSubsIdx := -1
	if idx, exists := headerMap["active_substances"]; exists {
		activeSubsIdx = idx
	} else if idx, exists := headerMap["sostanze_attive"]; exists {
		activeSubsIdx = idx
	}

	// Optional fields
	regDateIdx := -1
	if idx, exists := headerMap["registration_date"]; exists {
		regDateIdx = idx
	} else if idx, exists := headerMap["data_registrazione"]; exists {
		regDateIdx = idx
	}

	revDateIdx := -1
	if idx, exists := headerMap["revocation_date"]; exists {
		revDateIdx = idx
	} else if idx, exists := headerMap["data_decorrenza_revoca"]; exists {
		revDateIdx = idx
	}

	safetyDaysIdx := -1
	if idx, exists := headerMap["safety_interval_days"]; exists {
		safetyDaysIdx = idx
	}

	hazardIdx := -1
	if idx, exists := headerMap["hazard_classification"]; exists {
		hazardIdx = idx
	} else if idx, exists := headerMap["indicazioni_di_pericolo"]; exists {
		hazardIdx = idx
	}

	safetyInstructionsIdx := -1
	if idx, exists := headerMap["safety_instructions"]; exists {
		safetyInstructionsIdx = idx
	}

	// Verify mandatory headers mapping
	if regNumIdx == -1 || commNameIdx == -1 || activeSubsIdx == -1 {
		return 0, fmt.Errorf("missing mandatory header columns (reg_num/num_registrazione, name/denominazione, substances/sostanze_attive)")
	}

	db := database.DB
	tx, err := db.Begin()
	if err != nil {
		return 0, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	// Prepare upsert statement
	stmt, err := tx.Prepare(`
		INSERT INTO pesticides (
			registration_number, commercial_name, active_substances, 
			registration_date, revocation_date, safety_interval_days, 
			hazard_classification, safety_instructions, last_updated
		) 
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW())
		ON CONFLICT (registration_number) DO UPDATE SET
			commercial_name = EXCLUDED.commercial_name,
			active_substances = EXCLUDED.active_substances,
			registration_date = EXCLUDED.registration_date,
			revocation_date = EXCLUDED.revocation_date,
			safety_interval_days = EXCLUDED.safety_interval_days,
			hazard_classification = EXCLUDED.hazard_classification,
			safety_instructions = EXCLUDED.safety_instructions,
			last_updated = NOW()
	`)
	if err != nil {
		return 0, fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	count := 0
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			// Skip malformed records to keep importing robust
			continue
		}

		regNumStr := record[regNumIdx]
		regNum, err := strconv.Atoi(strings.TrimSpace(regNumStr))
		if err != nil {
			// Skip row if registration number is not parsed (common for some footer rows)
			continue
		}

		commName := strings.TrimSpace(record[commNameIdx])
		activeSubs := strings.TrimSpace(record[activeSubsIdx])

		// Flexible date parsing
		var regDate *time.Time
		if regDateIdx != -1 {
			regDate, _ = ParseFlexibleDate(record[regDateIdx])
		}

		var revDate *time.Time
		if revDateIdx != -1 {
			revDate, _ = ParseFlexibleDate(record[revDateIdx])
		}

		// Safety interval fallback (default to 20 days if missing in Ministry CSV)
		safetyDays := 20
		if safetyDaysIdx != -1 && record[safetyDaysIdx] != "" {
			d, err := strconv.Atoi(strings.TrimSpace(record[safetyDaysIdx]))
			if err == nil {
				safetyDays = d
			}
		}

		hazard := ""
		if hazardIdx != -1 {
			hazard = strings.TrimSpace(record[hazardIdx])
			if hazard == "-" {
				hazard = ""
			}
		}

		instructions := ""
		if safetyInstructionsIdx != -1 {
			instructions = strings.TrimSpace(record[safetyInstructionsIdx])
		}

		_, err = stmt.Exec(
			regNum, commName, activeSubs, 
			regDate, revDate, safetyDays, 
			hazard, instructions,
		)
		if err != nil {
			return count, fmt.Errorf("failed to execute insert for reg_num %d: %w", regNum, err)
		}
		count++
	}

	if err := tx.Commit(); err != nil {
		return count, fmt.Errorf("failed to commit transaction: %w", err)
	}

	log.Printf("Successfully imported %d pesticides", count)
	return count, nil
}

// DownloadAndImportPesticides downloads the CSV from the specified URL after strict validation and imports it
func DownloadAndImportPesticides(urlStr string) (int, error) {
	validatedURL, err := ValidateDownloadURL(urlStr)
	if err != nil {
		return 0, fmt.Errorf("URL validation failed: %w", err)
	}

	log.Printf("Downloading pesticide dataset via curl from trusted source: %s", validatedURL.String())

	// Create a temp file to store the downloaded content
	tempFile, err := os.CreateTemp("", "pesticides-*.csv")
	if err != nil {
		return 0, fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tempFile.Name())
	_ = tempFile.Close() // Close it so curl can write directly to the path

	// Execute curl with HTTPS-only protocol enforcement and "--" argument boundary protection
	cmd := exec.Command("curl", "-sSL", "--proto", "=https", "-A", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36", "-o", tempFile.Name(), "--", validatedURL.String()) // #nosec G204 - target validated against trusted HTTPS domain whitelist and isolated by '--'
	err = cmd.Run()
	if err != nil {
		return 0, fmt.Errorf("failed to download CSV via curl: %w", err)
	}

	return ImportPesticidesFromCSV(tempFile.Name())
}
