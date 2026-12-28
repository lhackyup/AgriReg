package main

import (
	"compress/gzip"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"agrireg/backend/database"
	"agrireg/backend/handlers"
	"agrireg/backend/storage"
)

func main() {
	log.Println("Starting AgriReg Backend Server...")

	// 1. Initialize DB and apply migrations
	db, err := database.InitDB()
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	defer db.Close()

	// 1b. Initialize File Storage
	if err := storage.InitStorage(); err != nil {
		log.Fatalf("Storage initialization failed: %v", err)
	}

	// 2. Setup router (using Go 1.22+ enhanced ServeMux router syntax)
	mux := http.NewServeMux()

	// --- Authentication Endpoints (Public & Protected) ---
	mux.HandleFunc("POST /api/v1/auth/register", handlers.EnableCORS(handlers.HandleRegister))
	mux.HandleFunc("POST /api/v1/auth/login", handlers.EnableCORS(handlers.HandleLogin))
	mux.HandleFunc("GET /api/v1/auth/me", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleMe)))
	mux.HandleFunc("GET /api/v1/auth/verify", handlers.EnableCORS(handlers.HandleVerifyEmail))
	mux.HandleFunc("POST /api/v1/auth/change-password", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleChangePassword)))
	mux.HandleFunc("GET /api/v1/auth/registration-status", handlers.EnableCORS(handlers.HandleGetRegistrationStatus))

	// Helper to protect operational routes requiring BOTH authentication AND a valid license
	protect := func(h http.HandlerFunc) http.HandlerFunc {
		return handlers.EnableCORS(handlers.AuthMiddleware(handlers.LicenseCheckMiddleware(h)))
	}

	// --- License Endpoints (Authenticated but exempt from license check itself) ---
	mux.HandleFunc("POST /api/v1/license/activate", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleLicenseActivate)))
	mux.HandleFunc("GET /api/v1/license/status", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleLicenseStatus)))

	// User Management Endpoints (Protected & Licensed)
	mux.HandleFunc("GET /api/v1/users", protect(handlers.HandleUsers))
	mux.HandleFunc("POST /api/v1/users", protect(handlers.HandleUsers))
	mux.HandleFunc("DELETE /api/v1/users/{id}/farms/{farm_id}", protect(handlers.HandleDissociateUser))
	mux.HandleFunc("DELETE /api/v1/users/{id}", protect(handlers.HandleDeleteUser))
	mux.HandleFunc("GET /api/v1/admin/email-settings", protect(handlers.HandleGetEmailSettings))
	mux.HandleFunc("POST /api/v1/admin/email-settings", protect(handlers.HandleSaveEmailSettings))
	mux.HandleFunc("POST /api/v1/admin/self-registration", protect(handlers.HandleSaveSelfRegistrationSettings))

	// Pesticides Dataset Importer (Admin Only & Licensed)
	mux.HandleFunc("POST /api/v1/pesticides/import", protect(handlers.HandlePesticidesImport))
	mux.HandleFunc("POST /api/v1/pesticides/upload", protect(handlers.HandlePesticidesUpload))

	// Master Data Endpoints (Protected & Licensed)
	mux.HandleFunc("GET /api/v1/farms", protect(handlers.HandleFarms))
	mux.HandleFunc("POST /api/v1/farms", protect(handlers.HandleFarms))
	mux.HandleFunc("PUT /api/v1/farms/{id}", protect(handlers.HandleFarmByID))
	
	mux.HandleFunc("GET /api/v1/operators", protect(handlers.HandleOperators))
	mux.HandleFunc("POST /api/v1/operators", protect(handlers.HandleOperators))
	mux.HandleFunc("PUT /api/v1/operators", protect(handlers.HandleOperators))
	mux.HandleFunc("DELETE /api/v1/operators", protect(handlers.HandleOperators))
	
	mux.HandleFunc("GET /api/v1/sprayers", protect(handlers.HandleSprayers))
	mux.HandleFunc("POST /api/v1/sprayers", protect(handlers.HandleSprayers))
	mux.HandleFunc("PUT /api/v1/sprayers", protect(handlers.HandleSprayers))
	mux.HandleFunc("DELETE /api/v1/sprayers", protect(handlers.HandleSprayers))

	mux.HandleFunc("GET /api/v1/tractors", protect(handlers.HandleTractors))
	mux.HandleFunc("POST /api/v1/tractors", protect(handlers.HandleTractors))
	mux.HandleFunc("PUT /api/v1/tractors", protect(handlers.HandleTractors))
	mux.HandleFunc("DELETE /api/v1/tractors", protect(handlers.HandleTractors))
	
	mux.HandleFunc("GET /api/v1/plots", protect(handlers.HandlePlots))
	mux.HandleFunc("POST /api/v1/plots", protect(handlers.HandlePlots))
	mux.HandleFunc("PUT /api/v1/plots", protect(handlers.HandlePlots))
	mux.HandleFunc("DELETE /api/v1/plots", protect(handlers.HandlePlots))
	
	mux.HandleFunc("GET /api/v1/plots/crops", protect(handlers.HandlePlotCrops))
	mux.HandleFunc("POST /api/v1/plots/crops", protect(handlers.HandlePlotCrops))
	mux.HandleFunc("PUT /api/v1/plots/crops", protect(handlers.HandlePlotCrops))
	mux.HandleFunc("DELETE /api/v1/plots/crops", protect(handlers.HandlePlotCrops))

	// Pesticides and Barcodes Lookup (Protected & Licensed)
	mux.HandleFunc("GET /api/v1/pesticides", protect(handlers.HandlePesticides))
	mux.HandleFunc("DELETE /api/v1/pesticides", protect(handlers.HandlePesticides))
	mux.HandleFunc("GET /api/v1/pesticides/count", protect(handlers.HandlePesticidesCount))
	mux.HandleFunc("GET /api/v1/pesticides/metadata", protect(handlers.HandlePesticidesMetadata))
	mux.HandleFunc("GET /api/v1/barcode/scan", protect(handlers.HandleBarcodeScan))
	mux.HandleFunc("POST /api/v1/barcode/map", protect(handlers.HandleBarcodeMap))
	mux.HandleFunc("POST /api/v1/barcode/import", protect(handlers.HandleBarcodeImport))
	mux.HandleFunc("GET /api/v1/barcode/mappings", protect(handlers.HandleBarcodeList))
	mux.HandleFunc("DELETE /api/v1/barcode/mappings/{barcode}", protect(handlers.HandleBarcodeDelete))

	// Purchase Invoices (Protected & Licensed)
	mux.HandleFunc("GET /api/v1/purchases", protect(handlers.HandlePurchases))
	mux.HandleFunc("POST /api/v1/purchases", protect(handlers.HandlePurchases))
	mux.HandleFunc("PUT /api/v1/purchases", protect(handlers.HandlePurchases))
	mux.HandleFunc("DELETE /api/v1/purchases", protect(handlers.HandlePurchases))

	// Waste Disposals Register (FIR) (Protected & Licensed)
	mux.HandleFunc("GET /api/v1/waste-disposals", protect(handlers.HandleWasteDisposals))
	mux.HandleFunc("POST /api/v1/waste-disposals", protect(handlers.HandleWasteDisposals))
	mux.HandleFunc("PUT /api/v1/waste-disposals", protect(handlers.HandleWasteDisposals))
	mux.HandleFunc("DELETE /api/v1/waste-disposals", protect(handlers.HandleWasteDisposals))

	// Harvest & Transformation Register (Protected & Licensed)
	mux.HandleFunc("GET /api/v1/harvests", protect(handlers.HandleHarvests))
	mux.HandleFunc("POST /api/v1/harvests", protect(handlers.HandleHarvests))
	mux.HandleFunc("PUT /api/v1/harvests", protect(handlers.HandleHarvests))
	mux.HandleFunc("DELETE /api/v1/harvests", protect(handlers.HandleHarvests))

	// Agronomic Diary / Operations Log (Protected & Licensed)
	mux.HandleFunc("GET /api/v1/agronomic-logs", protect(handlers.HandleAgronomicLogs))
	mux.HandleFunc("POST /api/v1/agronomic-logs", protect(handlers.HandleAgronomicLogs))
	mux.HandleFunc("PUT /api/v1/agronomic-logs", protect(handlers.HandleAgronomicLogs))
	mux.HandleFunc("DELETE /api/v1/agronomic-logs", protect(handlers.HandleAgronomicLogs))

	// Field Tasks / Operational Checklist (Protected & Licensed)
	mux.HandleFunc("GET /api/v1/field-tasks", protect(handlers.HandleFieldTasks))
	mux.HandleFunc("POST /api/v1/field-tasks", protect(handlers.HandleFieldTasks))
	mux.HandleFunc("PUT /api/v1/field-tasks", protect(handlers.HandleFieldTasks))
	mux.HandleFunc("DELETE /api/v1/field-tasks", protect(handlers.HandleFieldTasks))

	// Machinery Maintenance Register (Protected & Licensed)
	mux.HandleFunc("GET /api/v1/machinery-maintenance", protect(handlers.HandleMachineryMaintenance))
	mux.HandleFunc("POST /api/v1/machinery-maintenance", protect(handlers.HandleMachineryMaintenance))
	mux.HandleFunc("PUT /api/v1/machinery-maintenance", protect(handlers.HandleMachineryMaintenance))
	mux.HandleFunc("DELETE /api/v1/machinery-maintenance", protect(handlers.HandleMachineryMaintenance))

	// Simplified Farm Finances / Transactions (Protected & Licensed)
	mux.HandleFunc("GET /api/v1/transactions", protect(handlers.HandleTransactions))
	mux.HandleFunc("POST /api/v1/transactions", protect(handlers.HandleTransactions))
	mux.HandleFunc("PUT /api/v1/transactions", protect(handlers.HandleTransactions))
	mux.HandleFunc("DELETE /api/v1/transactions", protect(handlers.HandleTransactions))

	// MCP Personal Access Tokens & Streamable HTTP MCP Server
	mux.HandleFunc("GET /api/v1/mcp-tokens", protect(handlers.HandleMCPTokens))
	mux.HandleFunc("POST /api/v1/mcp-tokens", protect(handlers.HandleMCPTokens))
	mux.HandleFunc("DELETE /api/v1/mcp-tokens", protect(handlers.HandleMCPTokens))
	mux.HandleFunc("POST /mcp", handlers.EnableCORS(handlers.HandleMCP))
	mux.HandleFunc("GET /mcp", handlers.EnableCORS(handlers.HandleMCP))
	mux.HandleFunc("OPTIONS /mcp", handlers.EnableCORS(handlers.HandleMCP))

	// OAuth 2.0 Provider & Discovery for remote MCP connectors (e.g. Gemini Web)
	mux.HandleFunc("GET /.well-known/oauth-protected-resource", handlers.EnableCORS(handlers.HandleMCPOAuthProtectedResource))
	mux.HandleFunc("GET /.well-known/oauth-protected-resource/mcp", handlers.EnableCORS(handlers.HandleMCPOAuthProtectedResource))
	mux.HandleFunc("GET /.well-known/oauth-authorization-server", handlers.EnableCORS(handlers.HandleMCPOAuthMetadata))
	mux.HandleFunc("GET /oauth/authorize", handlers.HandleMCPOAuthAuthorize)
	mux.HandleFunc("POST /oauth/authorize", handlers.HandleMCPOAuthAuthorize)
	mux.HandleFunc("POST /oauth/token", handlers.EnableCORS(handlers.HandleMCPOAuthToken))
	mux.HandleFunc("OPTIONS /oauth/token", handlers.EnableCORS(handlers.HandleMCPOAuthToken))

	// SIAN/Fascicolo Aziendale Integration (Protected & Licensed)
	mux.HandleFunc("POST /api/v1/sian/import-pdf", protect(handlers.HandleSIANImportPDF))
	mux.HandleFunc("POST /api/v1/sian/confirm-sync", protect(handlers.HandleSIANConfirmSync))
	mux.HandleFunc("GET /api/v1/sian/imports", protect(handlers.HandleSIANListImports))
	mux.HandleFunc("GET /api/v1/sian/export/gsaa", protect(handlers.HandleSIANExportGSAA))

	// Pesticide Treatment Log (Campania Journal) (Protected & Licensed)
	mux.HandleFunc("GET /api/v1/treatments", protect(handlers.HandleTreatments))
	mux.HandleFunc("POST /api/v1/treatments", protect(handlers.HandleTreatments))
	mux.HandleFunc("PUT /api/v1/treatments/{id}", protect(handlers.HandleTreatmentByID))
	mux.HandleFunc("DELETE /api/v1/treatments/{id}", protect(handlers.HandleTreatmentByID))
	mux.HandleFunc("GET /api/v1/treatments/export", protect(handlers.HandleRegisterExport))
	mux.HandleFunc("GET /api/v1/eppo", protect(handlers.HandleEPPOCodes))
	mux.HandleFunc("DELETE /api/v1/eppo", protect(handlers.HandleEPPOCodes))
	mux.HandleFunc("GET /api/v1/eppo/count", protect(handlers.HandleEPPOCount))
	mux.HandleFunc("POST /api/v1/eppo/import", protect(handlers.HandleEPPOImport))
	mux.HandleFunc("GET /api/v1/eppo/metadata", protect(handlers.HandleEPPOMetadata))

	// --- File Storage Endpoints (Protected & Licensed) ---
	mux.HandleFunc("POST /api/v1/storage/upload", protect(handlers.HandleStorageUpload))
	mux.HandleFunc("GET /api/v1/storage/url", protect(handlers.HandleGetStorageURL))



	// Healthcheck (Public)
	mux.HandleFunc("GET /health", handlers.EnableCORS(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	}))

	// 3. Static Files Server (Serves Vue frontend built files with SPA fallback)
	publicDir := filepath.Clean("public")
	fileServer := http.FileServer(http.Dir(publicDir))
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		// Clean the requested path to prevent path traversal
		cleanPath := filepath.Clean(r.URL.Path)
		targetPath := filepath.Join(publicDir, cleanPath)

		// Verify targetPath is strictly inside publicDir
		rel, err := filepath.Rel(publicDir, targetPath)
		if err != nil || strings.HasPrefix(rel, "..") {
			http.ServeFile(w, r, filepath.Join(publicDir, "index.html"))
			return
		}

		info, err := os.Stat(targetPath) // #nosec G703 - targetPath is cleaned and validated against directory escape with filepath.Rel
		if err != nil || info.IsDir() {
			if strings.HasPrefix(cleanPath, "/assets/") {
				http.NotFound(w, r)
				return
			}
			// File does not exist, fallback to index.html for SPA router
			w.Header().Set("Cache-Control", "no-cache")
			http.ServeFile(w, r, filepath.Join(publicDir, "index.html"))
			return
		}
		if strings.HasPrefix(cleanPath, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else if cleanPath == "/index.html" {
			w.Header().Set("Cache-Control", "no-cache")
		}
		fileServer.ServeHTTP(w, r)
	})

	// 4. Start server with configured timeouts to prevent Slowloris attacks
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           securityHeadersMiddleware(gzipMiddleware(mux)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Server listening on port %s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server failed: %v", err)
	}
}

type gzipResponseWriter struct {
	io.Writer
	http.ResponseWriter
}

func (w *gzipResponseWriter) Write(b []byte) (int, error) {
	return w.Writer.Write(b)
}

func (w *gzipResponseWriter) WriteHeader(statusCode int) {
	w.Header().Del("Content-Length")
	w.ResponseWriter.WriteHeader(statusCode)
}

func securityHeadersMiddleware(next http.Handler) http.Handler {
	csp := strings.Join([]string{
		"default-src 'self'",
		"script-src 'self' https://unpkg.com https://cdnjs.cloudflare.com",
		"style-src 'self' 'unsafe-inline' https://unpkg.com https://cdnjs.cloudflare.com https://fonts.googleapis.com",
		"img-src 'self' data: blob: https:",
		"connect-src 'self' https:",
		"font-src 'self' data: https://fonts.gstatic.com",
		"object-src 'none'",
		"base-uri 'self'",
		"frame-ancestors 'none'",
	}, "; ")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", csp)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

func gzipMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") || r.Method == http.MethodHead {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Add("Vary", "Accept-Encoding")
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Del("Content-Length")

		gz, err := gzip.NewWriterLevel(w, gzip.DefaultCompression)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		defer gz.Close()

		next.ServeHTTP(&gzipResponseWriter{Writer: gz, ResponseWriter: w}, r)
	})
}
