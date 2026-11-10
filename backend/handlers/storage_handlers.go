package handlers

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"agrireg/backend/storage"
)

// maxUploadSize represents the maximum file upload size (10 MB).
const maxUploadSize = 10 * 1024 * 1024

// HandleStorageUpload handles multipart file uploads to S3/MinIO.
func HandleStorageUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// 1. Retrieve farm_id and optional category
	farmID := r.FormValue("farm_id")
	if farmID == "" {
		farmID = r.URL.Query().Get("farm_id")
	}
	if farmID == "" {
		writeError(w, http.StatusBadRequest, "Missing farm_id parameter")
		return
	}

	category := r.FormValue("category")
	if category == "" {
		category = "general"
	}
	// Sanitize category to prevent path traversal
	category = filepath.Clean(category)
	category = strings.ReplaceAll(category, "..", "")
	category = strings.Trim(category, "/")

	// 2. Validate user role permissions on the target farm
	_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator"})
	if err != nil {
		if strings.Contains(err.Error(), "unauthorized") {
			writeError(w, http.StatusUnauthorized, err.Error())
		} else {
			writeError(w, http.StatusForbidden, err.Error())
		}
		return
	}

	// 3. Parse and enforce max upload size limit
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	err = r.ParseMultipartForm(maxUploadSize) // #nosec G120 - bounded by http.MaxBytesReader
	if err != nil {
		writeError(w, http.StatusBadRequest, "File too large. Max size allowed is 10MB.")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "Missing file in form data under key 'file'")
		return
	}
	defer file.Close()

	// 4. Validate file extensions
	ext := strings.ToLower(filepath.Ext(header.Filename))
	allowed := map[string]bool{
		".pdf":  true,
		".png":  true,
		".jpg":  true,
		".jpeg": true,
		".doc":  true,
		".docx": true,
		".txt":  true,
		".csv":  true,
	}
	if !allowed[ext] {
		writeError(w, http.StatusBadRequest, "Invalid file format. Allowed formats: PDF, PNG, JPG, JPEG, DOC, DOCX, TXT, CSV")
		return
	}

	// 5. Generate secure, unique filename and path
	uniqueID := generateUniqueID()
	cleanName := sanitizeFilename(header.Filename)
	filePath := fmt.Sprintf("farms/%s/%s/%s_%s", farmID, category, uniqueID, cleanName)

	// 6. Upload file to S3 bucket
	if storage.GlobalStorage == nil {
		writeError(w, http.StatusInternalServerError, "Storage provider is not initialized")
		return
	}

	_, err = storage.GlobalStorage.Upload(r.Context(), filePath, file)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to upload file: %v", err))
		return
	}

	// 7. Respond with the saved file path
	response := map[string]string{
		"file_path": filePath,
		"filename":  header.Filename,
	}
	writeJSON(w, http.StatusOK, response)
}

// HandleGetStorageURL generates a presigned URL to view/download a file.
func HandleGetStorageURL(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// 1. Get file path from query params
	filePath := r.URL.Query().Get("path")
	if filePath == "" {
		writeError(w, http.StatusBadRequest, "Missing path parameter")
		return
	}

	// 2. Extract farm_id from path to verify permission
	// Path pattern: farms/{farm_id}/{category}/{filename}
	parts := strings.Split(filePath, "/")
	if len(parts) < 3 || parts[0] != "farms" {
		writeError(w, http.StatusBadRequest, "Invalid file path format")
		return
	}
	farmID := parts[1]

	// 3. Validate permissions
	_, err := checkFarmAccess(r, farmID, []string{"admin", "owner", "operator", "read_only"})
	if err != nil {
		if strings.Contains(err.Error(), "unauthorized") {
			writeError(w, http.StatusUnauthorized, err.Error())
		} else {
			writeError(w, http.StatusForbidden, err.Error())
		}
		return
	}

	// 4. Generate presigned URL (15 minutes expiry)
	if storage.GlobalStorage == nil {
		writeError(w, http.StatusInternalServerError, "Storage provider is not initialized")
		return
	}

	urlStr, err := storage.GlobalStorage.GetPresignedURL(r.Context(), filePath, 15*time.Minute)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to generate URL: %v", err))
		return
	}

	response := map[string]string{
		"url": urlStr,
	}
	writeJSON(w, http.StatusOK, response)
}

// generateUniqueID creates a random 32-character hexadecimal string.
func generateUniqueID() string {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return fmt.Sprintf("%x", b)
}

// sanitizeFilename strips path elements and replaces non-alphanumeric characters with underscores.
func sanitizeFilename(name string) string {
	name = filepath.Base(name)
	var clean strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
			clean.WriteRune(r)
		} else {
			clean.WriteRune('_')
		}
	}
	return clean.String()
}
