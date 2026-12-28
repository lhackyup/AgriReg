package database

import (
	"crypto/rand"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/crypto/bcrypt"
)

var DB *sql.DB

// InitDB initializes the connection to the PostgreSQL database and applies migrations
func InitDB() (*sql.DB, error) {
	connStr := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if connStr == "" {
		host := getEnv("DB_HOST", "localhost")
		port := getEnv("DB_PORT", "5435") // Changed default port to 5435 to match our docker-compose config
		user := getEnv("DB_USER", "agrireg")
		password := os.Getenv("DB_PASSWORD")
		appEnv := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
		if password == "" {
			if appEnv == "production" {
				return nil, fmt.Errorf("FATAL SECURITY CONFIGURATION: DB_PASSWORD or DATABASE_URL environment variable is mandatory in production")
			}
			password = "agrireg_pass" // #nosec G101 - fallback only used in local development mode
		}
		dbname := getEnv("DB_NAME", "agrireg")

		sslmode := getEnv("DB_SSLMODE", "")
		if sslmode == "" {
			if appEnv == "production" {
				sslmode = "require"
			} else {
				sslmode = "disable"
			}
		}

		connStr = fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
			host, port, user, password, dbname, sslmode)
	}

	connStr = withSimpleProtocol(connStr)

	var db *sql.DB
	var err error

	// Retry connection because the DB container might take a few seconds to start
	for i := 0; i < 10; i++ {
		db, err = sql.Open("pgx", connStr)
		if err == nil {
			err = db.Ping()
			if err == nil {
				break
			}
			_ = db.Close()
		}
		log.Printf("Waiting for database connection (attempt %d/10)... error: %v", i+1, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Tune connection pool for remote PostgreSQL (e.g. Neon) to avoid repeated TLS/TCP handshakes
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	log.Println("Database connection established successfully")
	DB = db

	// Apply migrations
	if err := applyMigrations(db); err != nil {
		return nil, fmt.Errorf("failed to apply migrations: %w", err)
	}

	// Create import_metadata table if not exists
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS import_metadata (
			key TEXT PRIMARY KEY,
			value TEXT,
			updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		)
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to create import_metadata table: %w", err)
	}

	// Create users table if not exists
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			email VARCHAR(255) UNIQUE NOT NULL,
			phone_number VARCHAR(50) NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			role VARCHAR(20) NOT NULL CHECK (role IN ('read_only', 'operator', 'owner', 'admin')),
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to create users table: %w", err)
	}

	// Upgrade users table with verification, password change, and approval columns if not exists
	_, err = db.Exec(`
		ALTER TABLE users ADD COLUMN IF NOT EXISTS is_verified BOOLEAN DEFAULT FALSE;
		ALTER TABLE users ADD COLUMN IF NOT EXISTS verification_token VARCHAR(255);
		ALTER TABLE users ADD COLUMN IF NOT EXISTS verification_token_expires_at TIMESTAMP WITH TIME ZONE;
		ALTER TABLE users ADD COLUMN IF NOT EXISTS must_change_password BOOLEAN DEFAULT FALSE;
		ALTER TABLE users ADD COLUMN IF NOT EXISTS is_approved BOOLEAN DEFAULT TRUE;
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to upgrade users table: %w", err)
	}

	// Upgrade operators table with new columns if not exists
	_, err = db.Exec(`
		ALTER TABLE operators ADD COLUMN IF NOT EXISTS fiscal_code VARCHAR(16);
		ALTER TABLE operators ADD COLUMN IF NOT EXISTS phone_number VARCHAR(50);
		ALTER TABLE operators ADD COLUMN IF NOT EXISTS email VARCHAR(255);
		ALTER TABLE operators ADD COLUMN IF NOT EXISTS operator_type VARCHAR(50) DEFAULT 'dipendente';
		ALTER TABLE operators ADD COLUMN IF NOT EXISTS license_issuance_date DATE;
		ALTER TABLE operators ADD COLUMN IF NOT EXISTS license_attachment_path VARCHAR(512);
		ALTER TABLE operators ADD COLUMN IF NOT EXISTS medical_expiration_date DATE;
		ALTER TABLE operators ADD COLUMN IF NOT EXISTS safety_course_expiration_date DATE;
		ALTER TABLE operators ADD COLUMN IF NOT EXISTS is_active BOOLEAN DEFAULT TRUE;
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to upgrade operators table with new columns: %w", err)
	}

	// Migrate existing users to verified so they don't get locked out
	var migrationRun bool
	err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM import_metadata WHERE key = 'migration_users_verified_v1')").Scan(&migrationRun)
	if err == nil && !migrationRun {
		_, err = db.Exec("UPDATE users SET is_verified = TRUE")
		if err == nil {
			_, _ = db.Exec("INSERT INTO import_metadata (key, value) VALUES ('migration_users_verified_v1', 'true')")
			log.Println("Migrated existing users to verified status successfully")
		}
	}

	// Create tractors table if not exists
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS tractors (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			farm_id UUID REFERENCES farms(id) ON DELETE CASCADE,
			brand VARCHAR(100) NOT NULL,
			model VARCHAR(100) NOT NULL,
			license_plate VARCHAR(50),
			serial_number VARCHAR(100),
			year INT,
			power_hp NUMERIC(6,2),
			traction_type VARCHAR(50),
			fuel_type VARCHAR(50),
			hourly_consumption NUMERIC(6,2),
			insurance_expiration_date DATE,
			last_revision_date DATE,
			next_revision_date DATE,
			uma_code VARCHAR(100),
			working_hours NUMERIC(8,2) DEFAULT 0.0,
			last_service_hours NUMERIC(8,2),
			next_service_hours NUMERIC(8,2),
			status VARCHAR(50) DEFAULT 'Attivo',
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to create tractors table: %w", err)
	}

	// Upgrade treatments table with tractor_id column if not exists
	_, err = db.Exec(`
		ALTER TABLE treatments ADD COLUMN IF NOT EXISTS tractor_id UUID REFERENCES tractors(id) ON DELETE SET NULL;
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to upgrade treatments table with tractor_id column: %w", err)
	}

	// Upgrade purchases table with discharge_date, status and expiration_date columns if not exists
	_, err = db.Exec(`
		ALTER TABLE purchases ADD COLUMN IF NOT EXISTS discharge_date DATE;
		ALTER TABLE purchases ADD COLUMN IF NOT EXISTS status VARCHAR(20) NOT NULL DEFAULT 'in_stock';
		ALTER TABLE purchases ADD COLUMN IF NOT EXISTS expiration_date DATE;
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to upgrade purchases table with discharge_date, status and expiration_date columns: %w", err)
	}

	// Create user_farms junction table if not exists
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS user_farms (
			user_id UUID REFERENCES users(id) ON DELETE CASCADE,
			farm_id UUID REFERENCES farms(id) ON DELETE CASCADE,
			PRIMARY KEY (user_id, farm_id)
		)
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to create user_farms table: %w", err)
	}

	// Create waste_disposals table if not exists
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS waste_disposals (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			farm_id UUID REFERENCES farms(id) ON DELETE CASCADE,
			disposal_date DATE NOT NULL,
			cer_code VARCHAR(20) NOT NULL,
			waste_description VARCHAR(255) NOT NULL,
			quantity NUMERIC(8,2) NOT NULL,
			unit_of_measure VARCHAR(10) NOT NULL DEFAULT 'kg',
			fir_number VARCHAR(100) NOT NULL,
			carrier_name VARCHAR(255) NOT NULL,
			disposal_site VARCHAR(255) NOT NULL,
			notes TEXT,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to create waste_disposals table: %w", err)
	}

	// Create harvests table if not exists
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS harvests (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			farm_id UUID NOT NULL REFERENCES farms(id) ON DELETE CASCADE,
			plot_id UUID REFERENCES plots(id) ON DELETE SET NULL,
			plot_crop_id UUID REFERENCES plot_crops(id) ON DELETE SET NULL,
			harvest_date DATE NOT NULL,
			crop_name VARCHAR(255) NOT NULL,
			raw_quantity NUMERIC(10,2) NOT NULL,
			raw_unit VARCHAR(20) NOT NULL DEFAULT 'kg',
			transformed_product VARCHAR(255),
			transformed_quantity NUMERIC(10,2),
			transformed_unit VARCHAR(20) DEFAULT 'kg',
			transformation_location VARCHAR(255),
			lot_number VARCHAR(100),
			notes TEXT,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to create harvests table: %w", err)
	}

	// Create agronomic_logs table if not exists
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS agronomic_logs (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			farm_id UUID NOT NULL REFERENCES farms(id) ON DELETE CASCADE,
			plot_id UUID REFERENCES plots(id) ON DELETE SET NULL,
			operator_id UUID REFERENCES operators(id) ON DELETE SET NULL,
			tractor_id UUID REFERENCES tractors(id) ON DELETE SET NULL,
			log_date DATE NOT NULL,
			category VARCHAR(50) NOT NULL,
			operation_name VARCHAR(255) NOT NULL,
			product_or_material VARCHAR(255),
			quantity NUMERIC(10,2),
			unit VARCHAR(20),
			nitrogen_pct NUMERIC(5,2),
			duration_hours NUMERIC(6,2),
			notes TEXT,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to create agronomic_logs table: %w", err)
	}

	_, err = db.Exec(`ALTER TABLE agronomic_logs ADD COLUMN IF NOT EXISTS fertilizer_type VARCHAR(20) DEFAULT 'organic'`)
	if err != nil {
		return nil, fmt.Errorf("failed to upgrade agronomic_logs table: %w", err)
	}

	// Create field_tasks table if not exists
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS field_tasks (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			farm_id UUID NOT NULL REFERENCES farms(id) ON DELETE CASCADE,
			plot_id UUID REFERENCES plots(id) ON DELETE SET NULL,
			agronomic_log_id UUID REFERENCES agronomic_logs(id) ON DELETE SET NULL,
			task_number INTEGER DEFAULT 0,
			title VARCHAR(255) NOT NULL,
			category VARCHAR(100) NOT NULL,
			scope VARCHAR(255),
			priority VARCHAR(20) NOT NULL DEFAULT 'medium',
			status VARCHAR(20) NOT NULL DEFAULT 'todo',
			due_label VARCHAR(100),
			due_date DATE,
			tools_materials TEXT,
			notes TEXT,
			completed_at DATE,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to create field_tasks table: %w", err)
	}

	// Create machinery_maintenance table if not exists
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS machinery_maintenance (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			farm_id UUID NOT NULL REFERENCES farms(id) ON DELETE CASCADE,
			tractor_id UUID REFERENCES tractors(id) ON DELETE SET NULL,
			sprayer_id UUID REFERENCES sprayers(id) ON DELETE SET NULL,
			maintenance_date DATE NOT NULL,
			maintenance_type VARCHAR(50) NOT NULL,
			description VARCHAR(255) NOT NULL,
			hours_at_maintenance NUMERIC(8,1),
			next_service_hours NUMERIC(8,1),
			next_due_date DATE,
			cost_eur NUMERIC(10,2),
			provider VARCHAR(255),
			notes TEXT,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to create machinery_maintenance table: %w", err)
	}

	// Create farm_transactions table if not exists
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS farm_transactions (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			farm_id UUID NOT NULL REFERENCES farms(id) ON DELETE CASCADE,
			plot_id UUID REFERENCES plots(id) ON DELETE SET NULL,
			transaction_date DATE NOT NULL,
			transaction_type VARCHAR(20) NOT NULL CHECK (transaction_type IN ('expense', 'income')),
			category VARCHAR(50) NOT NULL,
			description VARCHAR(255) NOT NULL,
			amount_eur NUMERIC(10,2) NOT NULL,
			crop_name VARCHAR(150),
			counterparty VARCHAR(255),
			notes TEXT,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to create farm_transactions table: %w", err)
	}

	// Create mcp_tokens table if not exists
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS mcp_tokens (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			farm_id UUID REFERENCES farms(id) ON DELETE CASCADE,
			name VARCHAR(120) NOT NULL,
			token_prefix VARCHAR(24) NOT NULL,
			token_hash VARCHAR(64) UNIQUE NOT NULL,
			scope VARCHAR(20) NOT NULL DEFAULT 'read_only' CHECK (scope IN ('read_only', 'read_write')),
			expires_at TIMESTAMP WITH TIME ZONE,
			last_used_at TIMESTAMP WITH TIME ZONE,
			revoked_at TIMESTAMP WITH TIME ZONE,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to create mcp_tokens table: %w", err)
	}

	_, err = db.Exec(`ALTER TABLE mcp_tokens ADD COLUMN IF NOT EXISTS refresh_token_hash VARCHAR(64)`)
	if err != nil {
		return nil, fmt.Errorf("failed to upgrade mcp_tokens table: %w", err)
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS mcp_oauth_codes (
			code_hash VARCHAR(64) PRIMARY KEY,
			client_id VARCHAR(255) NOT NULL,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			redirect_uri TEXT NOT NULL,
			scope VARCHAR(50) NOT NULL,
			code_challenge VARCHAR(255),
			code_challenge_method VARCHAR(20),
			expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to create mcp_oauth_codes table: %w", err)
	}

	// Upgrade farms table with SIAN metadata if not exists
	_, err = db.Exec(`
		ALTER TABLE farms ADD COLUMN IF NOT EXISTS sian_status VARCHAR(50);
		ALTER TABLE farms ADD COLUMN IF NOT EXISTS sian_last_sync TIMESTAMP WITH TIME ZONE;
		ALTER TABLE farms ADD COLUMN IF NOT EXISTS pac_iban VARCHAR(34);
		ALTER TABLE farms ADD COLUMN IF NOT EXISTS legal_representative VARCHAR(255);
		ALTER TABLE farms ADD COLUMN IF NOT EXISTS rea_number VARCHAR(20);
		ALTER TABLE farms ADD COLUMN IF NOT EXISTS farm_type VARCHAR(20) NOT NULL DEFAULT 'professional';
		ALTER TABLE farms ALTER COLUMN vat_number DROP NOT NULL;
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to upgrade farms table with SIAN columns: %w", err)
	}

	// Upgrade operators table for PFnPO/PFnPE hobbyist support
	_, err = db.Exec(`
		ALTER TABLE operators ADD COLUMN IF NOT EXISTS no_license_pfnpo BOOLEAN NOT NULL DEFAULT FALSE;
		ALTER TABLE operators ALTER COLUMN license_number DROP NOT NULL;
		ALTER TABLE operators ALTER COLUMN license_expiration_date DROP NOT NULL;
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to upgrade operators table: %w", err)
	}

	// Upgrade plots table with possession/contract/soil columns if not exists
	_, err = db.Exec(`
		ALTER TABLE plots ADD COLUMN IF NOT EXISTS possession_type VARCHAR(50);
		ALTER TABLE plots ADD COLUMN IF NOT EXISTS contract_registration_number VARCHAR(100);
		ALTER TABLE plots ADD COLUMN IF NOT EXISTS contract_start_date DATE;
		ALTER TABLE plots ADD COLUMN IF NOT EXISTS contract_end_date DATE;
		ALTER TABLE plots ADD COLUMN IF NOT EXISTS soil_type VARCHAR(50);
		ALTER TABLE plots ADD COLUMN IF NOT EXISTS irrigation_type VARCHAR(50);
		ALTER TABLE plots ADD COLUMN IF NOT EXISTS cultivation_regime VARCHAR(50);
		ALTER TABLE plots ADD COLUMN IF NOT EXISTS is_nitrate_vulnerable BOOLEAN DEFAULT FALSE;
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to upgrade plots table with possession and soil columns: %w", err)
	}

	// Upgrade plot_crops table with status column if not exists
	_, err = db.Exec(`
		ALTER TABLE plot_crops ADD COLUMN IF NOT EXISTS status VARCHAR(20) NOT NULL DEFAULT 'active';
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to upgrade plot_crops table with status column: %w", err)
	}

	// Upgrade sprayers table with newer columns if not exists
	_, err = db.Exec(`
		ALTER TABLE sprayers ADD COLUMN IF NOT EXISTS sprayer_type VARCHAR(100);
		ALTER TABLE sprayers ADD COLUMN IF NOT EXISTS tank_capacity_liters NUMERIC(8,2);
		ALTER TABLE sprayers ADD COLUMN IF NOT EXISTS serial_number VARCHAR(100);
		ALTER TABLE sprayers ADD COLUMN IF NOT EXISTS calibration_certificate_num VARCHAR(100);
		ALTER TABLE sprayers ADD COLUMN IF NOT EXISTS next_calibration_date DATE;
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to upgrade sprayers table with new columns: %w", err)
	}

	// Create sian_imports table if not exists
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS sian_imports (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			farm_id UUID REFERENCES farms(id) ON DELETE CASCADE,
			imported_by UUID REFERENCES users(id) ON DELETE SET NULL,
			filename VARCHAR(255) NOT NULL,
			file_size BIGINT NOT NULL,
			parsed_plots_count INT NOT NULL DEFAULT 0,
			parsed_tractors_count INT NOT NULL DEFAULT 0,
			created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to create sian_imports table: %w", err)
	}

	// Upgrade sian_imports with pdf_file_path column
	_, err = db.Exec(`
		ALTER TABLE sian_imports ADD COLUMN IF NOT EXISTS pdf_file_path TEXT;
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to upgrade sian_imports with pdf_file_path: %w", err)
	}

	// Seed initial admin and sample farm data
	if err := seedInitialData(db); err != nil {
		log.Printf("Warning: failed to seed initial data: %v", err)
	}

	if err := SeedEPPOCodes(db); err != nil {
		log.Printf("Warning: failed to seed EPPO codes: %v", err)
	}

	// Ensure performance indexes exist (runs after SeedEPPOCodes so eppo_codes table exists)
	ensureIndexes(db)

	return db, nil
}

// withSimpleProtocol ensures default_query_exec_mode=simple_protocol is set so pgx works
// seamlessly with both direct PostgreSQL and transaction-mode poolers (e.g. Neon PgBouncer).
func withSimpleProtocol(connStr string) string {
	if strings.Contains(connStr, "default_query_exec_mode") {
		return connStr
	}
	if strings.HasPrefix(connStr, "postgres://") || strings.HasPrefix(connStr, "postgresql://") {
		if strings.Contains(connStr, "?") {
			return connStr + "&default_query_exec_mode=simple_protocol"
		}
		return connStr + "?default_query_exec_mode=simple_protocol"
	}
	return connStr + " default_query_exec_mode=simple_protocol"
}

func ensureIndexes(db *sql.DB) {
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_operators_farm_id ON operators(farm_id)",
		"CREATE INDEX IF NOT EXISTS idx_sprayers_farm_id ON sprayers(farm_id)",
		"CREATE INDEX IF NOT EXISTS idx_tractors_farm_id ON tractors(farm_id)",
		"CREATE INDEX IF NOT EXISTS idx_plots_farm_id ON plots(farm_id)",
		"CREATE INDEX IF NOT EXISTS idx_plot_crops_plot_id_status ON plot_crops(plot_id, status)",
		"CREATE INDEX IF NOT EXISTS idx_purchases_farm_id ON purchases(farm_id)",
		"CREATE INDEX IF NOT EXISTS idx_treatments_farm_id_date ON treatments(farm_id, treatment_date DESC)",
		"CREATE INDEX IF NOT EXISTS idx_treatments_plot_id ON treatments(plot_id)",
		"CREATE INDEX IF NOT EXISTS idx_waste_disposals_farm_id ON waste_disposals(farm_id)",
		"CREATE INDEX IF NOT EXISTS idx_harvests_farm_id_date ON harvests(farm_id, harvest_date DESC)",
		"CREATE INDEX IF NOT EXISTS idx_agronomic_logs_farm_id_date ON agronomic_logs(farm_id, log_date DESC)",
		"CREATE INDEX IF NOT EXISTS idx_field_tasks_farm_id ON field_tasks(farm_id, created_at DESC)",
		"CREATE INDEX IF NOT EXISTS idx_machinery_maintenance_farm_id_date ON machinery_maintenance(farm_id, maintenance_date DESC)",
		"CREATE INDEX IF NOT EXISTS idx_farm_transactions_farm_id_date ON farm_transactions(farm_id, transaction_date DESC)",
		"CREATE INDEX IF NOT EXISTS idx_mcp_tokens_user_id ON mcp_tokens(user_id)",
		"CREATE INDEX IF NOT EXISTS idx_sian_imports_farm_id ON sian_imports(farm_id)",
		"CREATE INDEX IF NOT EXISTS idx_eppo_codes_eppo_type_sci ON eppo_codes(eppo_type, scientific_name)",
	}
	for _, stmt := range indexes {
		if _, err := db.Exec(stmt); err != nil {
			log.Printf("Warning: failed to create index (%s): %v", stmt, err)
		}
	}

	// Best-effort trigram indexes for ILIKE '%...%' autocomplete queries
	if _, err := db.Exec("CREATE EXTENSION IF NOT EXISTS pg_trgm"); err == nil {
		trgmIndexes := []string{
			"CREATE INDEX IF NOT EXISTS idx_eppo_codes_sci_trgm ON eppo_codes USING gin (scientific_name gin_trgm_ops)",
			"CREATE INDEX IF NOT EXISTS idx_eppo_codes_it_trgm ON eppo_codes USING gin (italian_name gin_trgm_ops)",
			"CREATE INDEX IF NOT EXISTS idx_pesticides_name_trgm ON pesticides USING gin (commercial_name gin_trgm_ops)",
		}
		for _, stmt := range trgmIndexes {
			if _, err := db.Exec(stmt); err != nil {
				log.Printf("Warning: failed to create trigram index (%s): %v", stmt, err)
			}
		}
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

// applyMigrations reads the SQL migration file and executes it
func applyMigrations(db *sql.DB) error {
	migrationPath := filepath.Clean(getEnv("MIGRATION_PATH", "migrations/0001_init.up.sql"))
	log.Printf("Applying SQL migrations from %s", migrationPath)

	content, err := os.ReadFile(migrationPath) // #nosec G304 - startup migration script path configured via environment
	if err != nil {
		return fmt.Errorf("could not read migration file %s: %w", migrationPath, err)
	}

	_, err = db.Exec(string(content))
	if err != nil {
		return fmt.Errorf("error executing migration sql: %w", err)
	}

	log.Println("Database migrations applied successfully")
	return nil
}

func seedInitialData(db *sql.DB) error {
	var adminUserID string
	// 1. Seed or retrieve admin user
	err := db.QueryRow("SELECT id FROM users WHERE email = 'admin'").Scan(&adminUserID)
	if err == sql.ErrNoRows {
		adminPassword := strings.TrimSpace(os.Getenv("ADMIN_PASSWORD"))
		isGenerated := false
		appEnv := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
		if adminPassword == "" {
			if appEnv == "development" {
				adminPassword = "admin"
			} else {
				adminPassword = generateSecureRandomPassword(16)
				isGenerated = true
			}
		}

		adminHashBytes, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("failed to hash admin password: %w", err)
		}

		mustChange := isGenerated
		if appEnv == "development" {
			mustChange = false
		}

		err = db.QueryRow(`
			INSERT INTO users (email, phone_number, password_hash, role, is_verified, must_change_password, is_approved)
			VALUES ('admin', '+390000000000', $1, 'admin', TRUE, $2, TRUE)
			ON CONFLICT (email) DO NOTHING
			RETURNING id
		`, string(adminHashBytes), mustChange).Scan(&adminUserID)
		if err != nil {
			if err == sql.ErrNoRows {
				_ = db.QueryRow("SELECT id FROM users WHERE email = 'admin'").Scan(&adminUserID)
			} else {
				return fmt.Errorf("failed to seed admin user: %w", err)
			}
		}

		if isGenerated {
			secretFile := filepath.Join(os.TempDir(), "agrireg_initial_admin_password.txt")
			if writeErr := os.WriteFile(secretFile, []byte(adminPassword+"\n"), 0600); writeErr == nil {
				log.Printf("SECURITY NOTICE: Initial Admin account created with a generated temporary password. Retrieve it from %s (mode 0600) and delete the file after first login, or set ADMIN_PASSWORD env var.", secretFile)
			} else {
				log.Printf("SECURITY NOTICE: Initial Admin account created with a generated temporary password, but could not write secret file: %v. Set ADMIN_PASSWORD env var to configure it.", writeErr)
			}
		}
	} else if err != nil {
		return fmt.Errorf("failed to check existing admin user: %w", err)
	}

	if strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV"))) == "development" {
		_, _ = db.Exec("UPDATE users SET must_change_password = FALSE WHERE email = 'admin'")
	}

	// 2. Seed read_only demo user: only in development or if explicitly enabled
	appEnv := strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV")))
	var demoUserIDs []string
	if appEnv != "production" || os.Getenv("ENABLE_DEMO_ACCOUNT") == "true" {
		demoPassword := getEnv("DEMO_PASSWORD", "demo")
		demoHashBytes, err := bcrypt.GenerateFromPassword([]byte(demoPassword), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("failed to hash demo password: %w", err)
		}
		demoHash := string(demoHashBytes)

		for _, demoEmail := range []string{"demo", "demo@agrireg.it"} {
			var dID string
			err := db.QueryRow(`
				INSERT INTO users (email, phone_number, password_hash, role, is_verified, must_change_password, is_approved)
				VALUES ($1, '+390000000001', $2, 'read_only', TRUE, FALSE, TRUE)
				ON CONFLICT (email) DO UPDATE 
					SET password_hash = $2, role = 'read_only', is_verified = TRUE, must_change_password = FALSE, is_approved = TRUE
				RETURNING id
			`, demoEmail, demoHash).Scan(&dID)
			if err == nil && dID != "" {
				demoUserIDs = append(demoUserIDs, dID)
			} else {
				_ = db.QueryRow("SELECT id FROM users WHERE email = $1", demoEmail).Scan(&dID)
				if dID != "" {
					demoUserIDs = append(demoUserIDs, dID)
				}
			}
		}

		// Ensure demo users are never forced to change password
		_, _ = db.Exec("UPDATE users SET is_verified = TRUE, is_approved = TRUE, must_change_password = FALSE WHERE role = 'read_only' AND email IN ('demo', 'demo@agrireg.it')")
		log.Println("Database seeded with demo read-only users successfully")
	}

	// 3. Seed sample showcase farm data if no farm exists
	if err := seedSampleFarmData(db, adminUserID, demoUserIDs); err != nil {
		log.Printf("Warning: failed to seed sample farm data: %v", err)
	}

	// 4. Seed sample hobbyist demo farm data if not exists
	if err := seedHobbyistDemoFarmData(db, adminUserID, demoUserIDs); err != nil {
		log.Printf("Warning: failed to seed hobbyist demo farm data: %v", err)
	}

	return nil
}

func generateSecureRandomPassword(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*"
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "AgriReg2026!Tmp"
	}
	for i, b := range bytes {
		bytes[i] = charset[int(b)%len(charset)]
	}
	return string(bytes)
}

func seedSampleFarmData(db *sql.DB, adminID string, demoIDs []string) error {
	var demoFarmExists bool
	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM farms WHERE vat_number = 'IT01234567890')").Scan(&demoFarmExists)
	if err != nil {
		return err
	}
	if demoFarmExists {
		return nil
	}

	log.Println("Seeding sample showcase farm data (Azienda Agricola Demo - Le Colline)...")

	// 1. Create sample Farm
	var farmID string
	err = db.QueryRow(`
		INSERT INTO farms (
			company_name, vat_number, tax_code, owner_name, address, municipality, postal_code, province,
			sian_status, pac_iban, legal_representative, rea_number
		) VALUES (
			'Azienda Agricola Demo - Le Colline', 'IT01234567890', 'LECOLL90A01H501Z', 'Mario Rossi',
			'Via delle Vigne 12', 'San Gimignano', '53037', 'SI',
			'validato', 'IT60X0542811101000000123456', 'Mario Rossi', 'SI-145892'
		) RETURNING id
	`).Scan(&farmID)
	if err != nil {
		return fmt.Errorf("failed to seed demo farm: %w", err)
	}

	// Associate farm with admin and demo users
	allUserIDs := append([]string{adminID}, demoIDs...)
	for _, uID := range allUserIDs {
		if uID != "" {
			_, _ = db.Exec("INSERT INTO user_farms (user_id, farm_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", uID, farmID)
		}
	}

	// 2. Operators
	var op1ID, op2ID string
	_ = db.QueryRow(`
		INSERT INTO operators (
			farm_id, name, license_number, license_expiration_date, fiscal_code, phone_number, email,
			operator_type, license_issuance_date, medical_expiration_date, safety_course_expiration_date, is_active
		) VALUES (
			$1, 'Mario Rossi', 'PAN-TOS-2022-0491', CURRENT_DATE + INTERVAL '400 days', 'RSSMRA75C12H501K', '+39 333 1234567', 'mario.rossi@lecolline.it',
			'titolare', '2022-05-20', CURRENT_DATE + INTERVAL '300 days', CURRENT_DATE + INTERVAL '500 days', TRUE
		) RETURNING id
	`, farmID).Scan(&op1ID)

	_ = db.QueryRow(`
		INSERT INTO operators (
			farm_id, name, license_number, license_expiration_date, fiscal_code, phone_number, email,
			operator_type, license_issuance_date, medical_expiration_date, safety_course_expiration_date, is_active
		) VALUES (
			$1, 'Luca Bianchi', 'PAN-TOS-2023-0812', CURRENT_DATE + INTERVAL '700 days', 'BNCLCU88D15H501P', '+39 338 7654321', 'luca.bianchi@lecolline.it',
			'dipendente', '2023-09-15', CURRENT_DATE + INTERVAL '250 days', CURRENT_DATE + INTERVAL '450 days', TRUE
		) RETURNING id
	`, farmID).Scan(&op2ID)

	// 3. Sprayer
	var sprayerID string
	_ = db.QueryRow(`
		INSERT INTO sprayers (
			farm_id, brand, model, last_calibration_date, average_water_volume,
			sprayer_type, tank_capacity_liters, serial_number, calibration_certificate_num, next_calibration_date
		) VALUES (
			$1, 'Caffini', 'Genius 1000L', '2024-03-10', 400.0,
			'Atomizzatore Trainato', 1000.0, 'CAF-2021-9981', 'TAR-2024-00431', CURRENT_DATE + INTERVAL '600 days'
		) RETURNING id
	`, farmID).Scan(&sprayerID)

	// 4. Tractor
	var tractorID string
	_ = db.QueryRow(`
		INSERT INTO tractors (
			farm_id, brand, model, license_plate, serial_number, year, power_hp, traction_type,
			fuel_type, hourly_consumption, uma_code, working_hours, insurance_expiration_date,
			last_revision_date, next_revision_date, status
		) VALUES (
			$1, 'New Holland', 'T4.75V Vigneto', 'AA123BB', 'NH-883492', 2021, 75.0, '4WD',
			'Diesel', 6.5, 'UMA-SI-2022-771', 420.5, CURRENT_DATE + INTERVAL '200 days',
			'2024-04-15', CURRENT_DATE + INTERVAL '500 days', 'Attivo'
		) RETURNING id
	`, farmID).Scan(&tractorID)

	// 5. Plots
	var plot1ID, plot2ID, plot3ID string
	_ = db.QueryRow(`
		INSERT INTO plots (
			farm_id, gsaa_code, name, municipality, cadastral_sheet, cadastral_parcel,
			area_hectares, soil_type, irrigation_type, cultivation_regime, is_nitrate_vulnerable, geom
		) VALUES (
			$1, 'GSAA-001', 'Vigna Vecchia (Collina Sud)', 'San Gimignano', '14', '235',
			2.45, 'Argilloso-Calcareo', 'Goccia', 'Biologico', FALSE,
			ST_GeomFromText('POLYGON((11.0425 43.4680, 11.0450 43.4680, 11.0450 43.4700, 11.0425 43.4700, 11.0425 43.4680))', 4326)
		) RETURNING id
	`, farmID).Scan(&plot1ID)

	_ = db.QueryRow(`
		INSERT INTO plots (
			farm_id, gsaa_code, name, municipality, cadastral_sheet, cadastral_parcel,
			area_hectares, soil_type, irrigation_type, cultivation_regime, is_nitrate_vulnerable
		) VALUES (
			$1, 'GSAA-002', 'Oliveto San Michele', 'San Gimignano', '14', '236',
			1.80, 'Medio impasto', 'Non irrigato', 'Integrata', FALSE
		) RETURNING id
	`, farmID).Scan(&plot2ID)

	_ = db.QueryRow(`
		INSERT INTO plots (
			farm_id, gsaa_code, name, municipality, cadastral_sheet, cadastral_parcel,
			area_hectares, soil_type, irrigation_type, cultivation_regime, is_nitrate_vulnerable
		) VALUES (
			$1, 'GSAA-003', 'Valle dei Pomodori', 'San Gimignano', '15', '88',
			1.20, 'Sciolto', 'Goccia', 'Integrata', FALSE
		) RETURNING id
	`, farmID).Scan(&plot3ID)

	// 6. Plot Crops
	if plot1ID != "" {
		_, _ = db.Exec(`
			INSERT INTO plot_crops (plot_id, crop_name, crop_eppo_code, area_hectares, status)
			VALUES ($1, 'Vitis vinifera (Sangiovese DOCG)', 'VITVI', 2.45, 'active')
		`, plot1ID)
	}
	if plot2ID != "" {
		_, _ = db.Exec(`
			INSERT INTO plot_crops (plot_id, crop_name, crop_eppo_code, area_hectares, status)
			VALUES ($1, 'Olea europaea (Frantoio/Leccino)', 'OLUEI', 1.80, 'active')
		`, plot2ID)
	}
	if plot3ID != "" {
		_, _ = db.Exec(`
			INSERT INTO plot_crops (plot_id, crop_name, crop_eppo_code, area_hectares, status)
			VALUES ($1, 'Solanum lycopersicum (Pomodoro da industria)', 'SOLLY', 1.20, 'active')
		`, plot3ID)
	}

	// 7. Reference Pesticides
	_, _ = db.Exec(`
		INSERT INTO pesticides (registration_number, commercial_name, active_substances, registration_date, safety_interval_days, hazard_classification, safety_instructions)
		VALUES 
			(10001, 'Copper Blue WG', 'Rame metallo (da solfato tribasico)', '2015-06-01', 20, 'Warning', 'Indossare guanti e occhiali di protezione.'),
			(10002, 'Sulfur Gold 80', 'Zolfo micronizzato 80%', '2016-04-12', 5, 'Attention', 'Non inalare la polvere durante la miscelazione.'),
			(10004, 'Tebu Shield 250', 'Tebuconazolo 250 g/l', '2018-02-15', 14, 'Warning', 'Tossico per gli organismi acquatici. Non contaminare le acque.')
		ON CONFLICT (registration_number) DO NOTHING
	`)

	// 8. Barcodes
	_, _ = db.Exec(`
		INSERT INTO barcode_mappings (barcode, registration_number)
		VALUES 
			('8001234567890', 10001),
			('8009876543210', 10002)
		ON CONFLICT (barcode) DO NOTHING
	`)

	// 9. Purchases (Stock)
	_, _ = db.Exec(`
		INSERT INTO purchases (farm_id, purchase_date, registration_number, purchased_quantity, invoice_number, status, expiration_date)
		VALUES 
			($1, CURRENT_DATE - INTERVAL '30 days', 10001, 25.0, 'FT-2024-089', 'in_stock', CURRENT_DATE + INTERVAL '730 days'),
			($1, CURRENT_DATE - INTERVAL '20 days', 10002, 50.0, 'FT-2024-095', 'in_stock', CURRENT_DATE + INTERVAL '730 days')
	`, farmID)

	// 10. Treatments
	if plot1ID != "" && op1ID != "" && sprayerID != "" {
		_, _ = db.Exec(`
			INSERT INTO treatments (
				farm_id, plot_id, operator_id, sprayer_id, tractor_id, treatment_date, start_time,
				registration_number, total_quantity_used, dosage_per_hectare, target_pest,
				eppo_crop_code, bbch_stage, is_contractor, notes
			) VALUES (
				$1, $2, $3, $4, $5, CURRENT_DATE - INTERVAL '10 days', '07:30:00',
				10001, 4.90, 2.0, 'Peronospora della vite (Plasmopara viticola)',
				'VITVI', 'BBCH 75', FALSE, 'Trattamento preventivo post piogge primaverili. Condizioni meteo ottimali.'
			)
		`, farmID, plot1ID, op1ID, sprayerID, tractorID)
	}

	if plot1ID != "" && op2ID != "" && sprayerID != "" {
		_, _ = db.Exec(`
			INSERT INTO treatments (
				farm_id, plot_id, operator_id, sprayer_id, tractor_id, treatment_date, start_time,
				registration_number, total_quantity_used, dosage_per_hectare, target_pest,
				eppo_crop_code, bbch_stage, is_contractor, notes
			) VALUES (
				$1, $2, $3, $4, $5, CURRENT_DATE - INTERVAL '3 days', '08:00:00',
				10002, 7.35, 3.0, 'Oidio della vite (Erysiphe necator)',
				'VITVI', 'BBCH 77', FALSE, 'Intervento anti-oidico programmato da disciplinare di difesa integrata.'
			)
		`, farmID, plot1ID, op2ID, sprayerID, tractorID)
	}

	// 11. Waste Disposal (FIR)
	_, _ = db.Exec(`
		INSERT INTO waste_disposals (
			farm_id, disposal_date, cer_code, waste_description, quantity, unit_of_measure,
			fir_number, carrier_name, disposal_site, notes
		) VALUES (
			$1, CURRENT_DATE - INTERVAL '15 days', '15 01 10*',
			'Imballaggi contenenti residui di sostanze pericolose (taniche bonificate)',
			18.5, 'kg', 'FIR-TOS-2024-0019', 'EcoSpurghi & Ambiente S.r.l.',
			'Impianto Recupero Rifiuti Speciali Valdelsa', 'Formulario vidimato digitalmente. Contenitori svuotati e lavati tre volte.'
		)
	`, farmID)

	log.Println("Showcase farm and sample agricultural records seeded successfully")
	return nil
}

func seedHobbyistDemoFarmData(db *sql.DB, adminID string, demoIDs []string) error {
	var hobbyFarmExists bool
	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM farms WHERE company_name = 'Hobbista Demo')").Scan(&hobbyFarmExists)
	if err != nil {
		return err
	}
	if hobbyFarmExists {
		return nil
	}

	log.Println("Seeding sample hobbyist showcase farm data (Hobbista Demo)...")

	// 1. Create Hobbyist Farm (no VAT number)
	var farmID string
	err = db.QueryRow(`
		INSERT INTO farms (
			company_name, vat_number, tax_code, owner_name, address, municipality, postal_code, province, farm_type
		) VALUES (
			'Hobbista Demo', NULL, 'VRDGLI82M54D612K', 'Giulia Verdi',
			'Via del Poggio 8', 'Greve in Chianti', '50022', 'FI', 'hobbyist'
		) RETURNING id
	`).Scan(&farmID)
	if err != nil {
		return fmt.Errorf("failed to seed hobbyist demo farm: %w", err)
	}

	// Associate farm with admin and demo users (read-only access for demo)
	allUserIDs := append([]string{adminID}, demoIDs...)
	for _, uID := range allUserIDs {
		if uID != "" {
			_, _ = db.Exec("INSERT INTO user_farms (user_id, farm_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", uID, farmID)
		}
	}

	// 2. Operator (non-professional PFnPE / PFnPO user without license)
	var opID string
	_ = db.QueryRow(`
		INSERT INTO operators (
			farm_id, name, license_number, license_expiration_date, fiscal_code, phone_number, email,
			operator_type, no_license_pfnpo, is_active
		) VALUES (
			$1, 'Giulia Verdi', NULL, NULL, 'VRDGLI82M54D612K', '+39 347 9876543', 'giulia.verdi@example.it',
			'titolare', TRUE, TRUE
		) RETURNING id
	`, farmID).Scan(&opID)

	// 3. Small Tractor / Walking Tractor
	var tractorID string
	_ = db.QueryRow(`
		INSERT INTO tractors (
			farm_id, brand, model, license_plate, serial_number, year, power_hp, traction_type,
			fuel_type, hourly_consumption, working_hours, insurance_expiration_date,
			last_revision_date, next_revision_date, status
		) VALUES (
			$1, 'BCS', 'Valiant 600', 'FI-90421', 'BCS-44102', 2019, 49.0, '4WD',
			'Diesel', 3.2, 85.0, CURRENT_DATE + INTERVAL '180 days',
			'2024-06-10', CURRENT_DATE + INTERVAL '450 days', 'Attivo'
		) RETURNING id
	`, farmID).Scan(&tractorID)

	// 4. Hobbyist Plots (small family plots, no GSAA/contracts)
	var plot1ID, plot2ID string
	_ = db.QueryRow(`
		INSERT INTO plots (
			farm_id, name, municipality, cadastral_sheet, cadastral_parcel,
			area_hectares, soil_type, irrigation_type, cultivation_regime, is_nitrate_vulnerable
		) VALUES (
			$1, 'Uliveto di Casa (45 piante)', 'Greve in Chianti', '12', '104',
			0.35, 'Medio impasto', 'Non irrigato', 'Biologico', FALSE
		) RETURNING id
	`, farmID).Scan(&plot1ID)

	_ = db.QueryRow(`
		INSERT INTO plots (
			farm_id, name, municipality, cadastral_sheet, cadastral_parcel,
			area_hectares, soil_type, irrigation_type, cultivation_regime, is_nitrate_vulnerable
		) VALUES (
			$1, 'Orto e Frutteto Familiare', 'Greve in Chianti', '12', '105',
			0.08, 'Sciolto', 'Goccia', 'Biologico', FALSE
		) RETURNING id
	`, farmID).Scan(&plot2ID)

	if plot1ID != "" {
		_, _ = db.Exec(`
			INSERT INTO plot_crops (plot_id, crop_name, crop_eppo_code, area_hectares, status)
			VALUES ($1, 'Olea europaea (Olivo)', 'OLUEI', 0.35, 'active')
		`, plot1ID)
	}
	if plot2ID != "" {
		_, _ = db.Exec(`
			INSERT INTO plot_crops (plot_id, crop_name, crop_eppo_code, area_hectares, status)
			VALUES ($1, 'Solanum lycopersicum (Orto misto)', 'SOLLY', 0.08, 'active')
		`, plot2ID)
	}

	// 5. Hobbyist (PFnPE / PFnPO) Reference Pesticides
	_, _ = db.Exec(`
		INSERT INTO pesticides (registration_number, commercial_name, active_substances, registration_date, safety_interval_days, hazard_classification, safety_instructions)
		VALUES
			(20001, 'Rame Giardino PFnPE', 'Ossicloruro di rame 20% (Uso non professionale)', '2020-03-01', 10, 'Attention', 'Prodotto PFnPE ad uso non professionale. Rispettare i 10 giorni di carenza.'),
			(20002, 'Zolfo Bagnabile PFnPE', 'Zolfo 80% (Uso non professionale)', '2020-03-15', 3, 'Attention', 'Prodotto PFnPE per orto e frutteto familiare.'),
			(20003, 'Sapone Molle Potassico Bio', 'Sali potassici di acidi grassi (PFnPE/PFnPO)', '2021-04-10', 0, 'None', 'Prodotto di origine naturale per controllo afidi su orticole.')
		ON CONFLICT (registration_number) DO NOTHING
	`)

	// 6. Purchases (Small hobbyist quantities in stock)
	_, _ = db.Exec(`
		INSERT INTO purchases (farm_id, purchase_date, registration_number, purchased_quantity, invoice_number, status, expiration_date)
		VALUES
			($1, CURRENT_DATE - INTERVAL '45 days', 20001, 1.5, 'SC-HOB-2026-01', 'in_stock', CURRENT_DATE + INTERVAL '700 days'),
			($1, CURRENT_DATE - INTERVAL '30 days', 20002, 2.0, 'SC-HOB-2026-02', 'in_stock', CURRENT_DATE + INTERVAL '700 days'),
			($1, CURRENT_DATE - INTERVAL '15 days', 20003, 1.0, 'SC-HOB-2026-03', 'in_stock', CURRENT_DATE + INTERVAL '500 days')
	`, farmID)

	// 7. Treatments (Backpack sprayer -> sprayer_id NULL, PFnPE products)
	if plot1ID != "" && opID != "" {
		_, _ = db.Exec(`
			INSERT INTO treatments (
				farm_id, plot_id, operator_id, sprayer_id, tractor_id, treatment_date, start_time,
				registration_number, total_quantity_used, dosage_per_hectare, target_pest,
				eppo_crop_code, bbch_stage, is_contractor, notes
			) VALUES (
				$1, $2, $3, NULL, NULL, CURRENT_DATE - INTERVAL '18 days', '08:30:00',
				20001, 0.45, 1.29, 'Occhio di pavone (Spilocaea oleagina)',
				'OLUEI', '', FALSE, 'Applicazione con pompa a spalla da 15L su piante di olivo.'
			)
		`, farmID, plot1ID, opID)
	}
	if plot2ID != "" && opID != "" {
		_, _ = db.Exec(`
			INSERT INTO treatments (
				farm_id, plot_id, operator_id, sprayer_id, tractor_id, treatment_date, start_time,
				registration_number, total_quantity_used, dosage_per_hectare, target_pest,
				eppo_crop_code, bbch_stage, is_contractor, notes
			) VALUES (
				$1, $2, $3, NULL, NULL, CURRENT_DATE - INTERVAL '4 days', '18:15:00',
				20003, 0.15, 1.88, 'Afidi delle orticole',
				'SOLLY', '', FALSE, 'Trattamento serale con spruzzatore manuale su pomodori e zucchine.'
			)
		`, farmID, plot2ID, opID)
	}

	// 8. Agronomic Diary (Diario Agronomico)
	_, _ = db.Exec(`
		INSERT INTO agronomic_logs (farm_id, plot_id, operator_id, tractor_id, log_date, category, operation_name, product_or_material, quantity, unit, nitrogen_pct, duration_hours, notes)
		VALUES
			($1, $2, $4, NULL, CURRENT_DATE - INTERVAL '40 days', 'pruning', 'Potatura invernale', NULL, NULL, NULL, NULL, 6.0, 'Potate tutte le 45 piante di olivo, rimossi succhioni e rami secchi.'),
			($1, $2, $4, NULL, CURRENT_DATE - INTERVAL '32 days', 'fertilization', 'Concimazione organica', 'Stallatico pellettato', 150.0, 'kg', 4.0, 2.0, 'Distribuito manualmente sotto chioma prima della pioggia.'),
			($1, $2, $4, $5, CURRENT_DATE - INTERVAL '12 days', 'tillage', 'Trinciatura', NULL, NULL, NULL, NULL, 2.5, 'Sfalcio e trinciatura erba tra le file con BCS Valiant 600.'),
			($1, $3, $4, NULL, CURRENT_DATE - INTERVAL '6 days', 'irrigation', 'Irrigazione a goccia', NULL, 1.2, 'm3', NULL, 2.0, 'Irrigazione serale dell''orto familiare.'),
			($1, $2, $4, NULL, CURRENT_DATE - INTERVAL '2 days', 'observation', 'Monitoraggio parassiti', NULL, NULL, NULL, NULL, NULL, 'Controllate trappole per mosca olearia: nessuna cattura rilevante.')
	`, farmID, plot1ID, plot2ID, opID, tractorID)

	// 9. Harvests & Transformations (Year-over-year demo)
	_, _ = db.Exec(`
		INSERT INTO harvests (farm_id, plot_id, harvest_date, crop_name, raw_quantity, raw_unit, transformed_product, transformed_quantity, transformed_unit, transformation_location, lot_number, notes)
		VALUES
			($1, $2, '2025-11-04', 'Olive', 4.5, 'quintali', 'Olio EVO', 67.5, 'kg', 'Frantoio Comunale Greve', 'OLIO-2025', 'Raccolta manuale con agevolatore, buona resa.'),
			($1, $2, '2026-11-02', 'Olive', 6.0, 'quintali', 'Olio EVO', 96.0, 'kg', 'Frantoio Comunale Greve', 'OLIO-2026', 'Annata di carica eccellente, molitura in giornata.')
	`, farmID, plot1ID)

	log.Println("Hobbyist showcase farm (Hobbista Demo) seeded successfully")
	return nil
}
