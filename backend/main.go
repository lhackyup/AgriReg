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

	// User Management Endpoints (Protected)
	mux.HandleFunc("GET /api/v1/users", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleUsers)))
	mux.HandleFunc("POST /api/v1/users", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleUsers)))
	mux.HandleFunc("DELETE /api/v1/users/{id}/farms/{farm_id}", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleDissociateUser)))
	mux.HandleFunc("DELETE /api/v1/users/{id}", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleDeleteUser)))

	// Pesticides Dataset Importer (Admin Only)
	mux.HandleFunc("POST /api/v1/pesticides/import", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandlePesticidesImport)))
	mux.HandleFunc("POST /api/v1/pesticides/upload", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandlePesticidesUpload)))

	// Master Data Endpoints (Protected)
	mux.HandleFunc("GET /api/v1/farms", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleFarms)))
	mux.HandleFunc("POST /api/v1/farms", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleFarms)))
	mux.HandleFunc("PUT /api/v1/farms/{id}", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleFarmByID)))
	
	mux.HandleFunc("GET /api/v1/operators", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleOperators)))
	mux.HandleFunc("POST /api/v1/operators", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleOperators)))
	
	mux.HandleFunc("GET /api/v1/sprayers", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleSprayers)))
	mux.HandleFunc("POST /api/v1/sprayers", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleSprayers)))
	
	mux.HandleFunc("GET /api/v1/plots", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandlePlots)))
	mux.HandleFunc("POST /api/v1/plots", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandlePlots)))

	// Pesticides and Barcodes Lookup (Protected)
	mux.HandleFunc("GET /api/v1/pesticides", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandlePesticides)))
	mux.HandleFunc("GET /api/v1/pesticides/count", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandlePesticidesCount)))
	mux.HandleFunc("GET /api/v1/pesticides/metadata", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandlePesticidesMetadata)))
	mux.HandleFunc("GET /api/v1/barcode/scan", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleBarcodeScan)))
	mux.HandleFunc("POST /api/v1/barcode/map", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleBarcodeMap)))
	mux.HandleFunc("POST /api/v1/barcode/import", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleBarcodeImport)))
	mux.HandleFunc("GET /api/v1/barcode/mappings", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleBarcodeList)))
	mux.HandleFunc("DELETE /api/v1/barcode/mappings/{barcode}", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleBarcodeDelete)))

	// Purchase Invoices (Protected)
	mux.HandleFunc("GET /api/v1/purchases", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandlePurchases)))
	mux.HandleFunc("POST /api/v1/purchases", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandlePurchases)))

	// Pesticide Treatment Log (Campania Journal) (Protected)
	mux.HandleFunc("GET /api/v1/treatments", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleTreatments)))
	mux.HandleFunc("POST /api/v1/treatments", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleTreatments)))
	mux.HandleFunc("PUT /api/v1/treatments/{id}", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleTreatmentByID)))
	mux.HandleFunc("DELETE /api/v1/treatments/{id}", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleTreatmentByID)))
	mux.HandleFunc("GET /api/v1/treatments/export", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleRegisterExport)))
	mux.HandleFunc("GET /api/v1/eppo", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleEPPOCodes)))
	mux.HandleFunc("GET /api/v1/eppo/count", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleEPPOCount)))
	mux.HandleFunc("POST /api/v1/eppo/import", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleEPPOImport)))
	mux.HandleFunc("GET /api/v1/eppo/metadata", handlers.EnableCORS(handlers.AuthMiddleware(handlers.HandleEPPOMetadata)))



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
