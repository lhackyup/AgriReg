package main

import (
	"log"
	"net/http"
	"os"

	"agrireg/backend/database"
	"agrireg/backend/handlers"
)

func main() {
	log.Println("Starting AgriReg Backend Server...")

	// 1. Initialize DB and apply migrations
	db, err := database.InitDB()
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}
	defer db.Close()

	// 2. Setup router (using Go 1.22+ enhanced ServeMux router syntax)
	mux := http.NewServeMux()

	// --- Authentication Endpoints (Public & Protected) ---
	mux.HandleFunc("POST /api/v1/auth/register", handlers.EnableCORS(handlers.HandleRegister))
	mux.HandleFunc("POST /api/v1/auth/login", handlers.EnableCORS(handlers.HandleLogin))
	mux.HandleFunc("GET /api/v1/auth/me", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleMe)))
	mux.HandleFunc("GET /api/v1/auth/verify", handlers.EnableCORS(handlers.HandleVerifyEmail))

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

	// Pesticides Dataset Importer (Admin Only & Licensed)
	mux.HandleFunc("POST /api/v1/pesticides/import", protect(handlers.HandlePesticidesImport))
	mux.HandleFunc("POST /api/v1/pesticides/upload", protect(handlers.HandlePesticidesUpload))

	// Master Data Endpoints (Protected & Licensed)
	mux.HandleFunc("GET /api/v1/farms", protect(handlers.HandleFarms))
	mux.HandleFunc("POST /api/v1/farms", protect(handlers.HandleFarms))
	mux.HandleFunc("PUT /api/v1/farms/{id}", protect(handlers.HandleFarmByID))
	
	mux.HandleFunc("GET /api/v1/operators", protect(handlers.HandleOperators))
	mux.HandleFunc("POST /api/v1/operators", protect(handlers.HandleOperators))
	
	mux.HandleFunc("GET /api/v1/sprayers", protect(handlers.HandleSprayers))
	mux.HandleFunc("POST /api/v1/sprayers", protect(handlers.HandleSprayers))
	
	mux.HandleFunc("GET /api/v1/plots", protect(handlers.HandlePlots))
	mux.HandleFunc("POST /api/v1/plots", protect(handlers.HandlePlots))
	mux.HandleFunc("PUT /api/v1/plots", protect(handlers.HandlePlots))
	mux.HandleFunc("DELETE /api/v1/plots", protect(handlers.HandlePlots))

	// Pesticides and Barcodes Lookup (Protected & Licensed)
	mux.HandleFunc("GET /api/v1/pesticides", protect(handlers.HandlePesticides))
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

	// Pesticide Treatment Log (Campania Journal) (Protected & Licensed)
	mux.HandleFunc("GET /api/v1/treatments", protect(handlers.HandleTreatments))
	mux.HandleFunc("POST /api/v1/treatments", protect(handlers.HandleTreatments))
	mux.HandleFunc("PUT /api/v1/treatments/{id}", protect(handlers.HandleTreatmentByID))
	mux.HandleFunc("DELETE /api/v1/treatments/{id}", protect(handlers.HandleTreatmentByID))
	mux.HandleFunc("GET /api/v1/treatments/export", protect(handlers.HandleRegisterExport))
	mux.HandleFunc("GET /api/v1/eppo", protect(handlers.HandleEPPOCodes))
	mux.HandleFunc("GET /api/v1/eppo/count", protect(handlers.HandleEPPOCount))
	mux.HandleFunc("POST /api/v1/eppo/import", protect(handlers.HandleEPPOImport))
	mux.HandleFunc("GET /api/v1/eppo/metadata", protect(handlers.HandleEPPOMetadata))



	// Healthcheck (Public)
	mux.HandleFunc("GET /health", handlers.EnableCORS(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	}))

	// 3. Static Files Server (Serves Vue frontend built files with SPA fallback)
	fileServer := http.FileServer(http.Dir("public"))
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		// Check if file exists on disk inside 'public' folder
		path := "public" + r.URL.Path
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			// File does not exist, fallback to index.html for SPA router
			http.ServeFile(w, r, "public/index.html")
			return
		}
		fileServer.ServeHTTP(w, r)
	})

	// 4. Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server listening on port %s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
