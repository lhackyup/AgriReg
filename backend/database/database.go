package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
)

var DB *sql.DB

// InitDB initializes the connection to the PostgreSQL database and applies migrations
func InitDB() (*sql.DB, error) {
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5435") // Changed default port to 5435 to match our docker-compose config
	user := getEnv("DB_USER", "agrireg")
	password := getEnv("DB_PASSWORD", "agrireg_pass")
	dbname := getEnv("DB_NAME", "agrireg")

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, password, dbname)

	var db *sql.DB
	var err error

	// Retry connection because the DB container might take a few seconds to start
	for i := 0; i < 10; i++ {
		db, err = sql.Open("postgres", connStr)
		if err == nil {
			err = db.Ping()
			if err == nil {
				break
			}
		}
		log.Printf("Waiting for database connection (attempt %d/10)... error: %v", i+1, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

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

	// Upgrade farms table with SIAN metadata if not exists
	_, err = db.Exec(`
		ALTER TABLE farms ADD COLUMN IF NOT EXISTS sian_status VARCHAR(50);
		ALTER TABLE farms ADD COLUMN IF NOT EXISTS sian_last_sync TIMESTAMP WITH TIME ZONE;
		ALTER TABLE farms ADD COLUMN IF NOT EXISTS pac_iban VARCHAR(34);
		ALTER TABLE farms ADD COLUMN IF NOT EXISTS legal_representative VARCHAR(255);
		ALTER TABLE farms ADD COLUMN IF NOT EXISTS rea_number VARCHAR(20);
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to upgrade farms table with SIAN columns: %w", err)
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

	return db, nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

// applyMigrations reads the SQL migration file and executes it
func applyMigrations(db *sql.DB) error {
	migrationPath := getEnv("MIGRATION_PATH", "migrations/0001_init.up.sql")
	log.Printf("Applying SQL migrations from %s", migrationPath)

	content, err := os.ReadFile(migrationPath)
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
	var userID string
	// Seed admin user: username 'admin', password 'admin'
	// The password hash corresponds to bcrypt hash of "admin"
	passwordHash := "$2a$10$A2Tpr6DU/KMtG8tzwN/df.OADtJtD3gaBlr54no7tdTyqbOzackxe"
	err := db.QueryRow(`
		INSERT INTO users (email, phone_number, password_hash, role, is_verified, must_change_password, is_approved)
		VALUES ('admin', '+390000000000', $1, 'admin', TRUE, TRUE, TRUE)
		ON CONFLICT (email) DO NOTHING
		RETURNING id
	`, passwordHash).Scan(&userID)
	if err != nil {
		if err == sql.ErrNoRows {
			// User already exists, retrieve ID
			err = db.QueryRow("SELECT id FROM users WHERE email = 'admin'").Scan(&userID)
			if err != nil {
				return fmt.Errorf("failed to retrieve admin user ID: %w", err)
			}
		} else {
			return fmt.Errorf("failed to seed admin user: %w", err)
		}
	}

	log.Println("Database seeded with default admin user successfully")
	return nil
}
