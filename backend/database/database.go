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

	// Upgrade users table with verification columns if not exists
	_, err = db.Exec(`
		ALTER TABLE users ADD COLUMN IF NOT EXISTS is_verified BOOLEAN DEFAULT FALSE;
		ALTER TABLE users ADD COLUMN IF NOT EXISTS verification_token VARCHAR(255);
		ALTER TABLE users ADD COLUMN IF NOT EXISTS verification_token_expires_at TIMESTAMP WITH TIME ZONE;
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to upgrade users table with verification columns: %w", err)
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
	var adminCount int
	err := db.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'admin'").Scan(&adminCount)
	if err != nil {
		return fmt.Errorf("failed to check existing admin users: %w", err)
	}

	if adminCount > 0 {
		log.Println("Administrators already exist in the database, skipping default admin seeding")
		return nil
	}

	var userID string
	// Inserisci utente admin se non esiste
	// La password inserita corrisponde all'hash bcrypt di "AdminPassword123!"
	passwordHash := "$2a$10$Jib3BfzrQ4mXe6GpzELNg.EZSfdMgCew1V46XJfYeSu6wPmvkzG8i"
	err = db.QueryRow(`
		INSERT INTO users (email, phone_number, password_hash, role, is_verified)
		VALUES ('admin@agrireg.it', '+393331234567', $1, 'admin', TRUE)
		ON CONFLICT (email) DO UPDATE SET phone_number = EXCLUDED.phone_number, is_verified = TRUE
		RETURNING id
	`, passwordHash).Scan(&userID)
	if err != nil {
		err = db.QueryRow("SELECT id FROM users WHERE email = 'admin@agrireg.it'").Scan(&userID)
		if err != nil {
			return fmt.Errorf("failed to ensure admin user: %w", err)
		}
	}

	log.Println("Database seeded with admin user successfully")
	return nil
}
