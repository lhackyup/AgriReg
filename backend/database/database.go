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
	var farmID string
	// 1. Inserisci azienda AgriSample se non esiste
	err := db.QueryRow(`
		INSERT INTO farms (company_name, vat_number, owner_name, municipality, postal_code, province)
		VALUES ('AgriSample', 'IT00000000000', 'Amministratore', 'Roma', '00100', 'RM')
		ON CONFLICT (vat_number) DO UPDATE SET company_name = EXCLUDED.company_name
		RETURNING id
	`).Scan(&farmID)
	if err != nil {
		// Se non restituisce id perché c'era già un record e non è cambiato nulla, recuperiamolo
		err = db.QueryRow("SELECT id FROM farms WHERE vat_number = 'IT00000000000'").Scan(&farmID)
		if err != nil {
			return fmt.Errorf("failed to ensure sample farm: %w", err)
		}
	}

	var userID string
	// 2. Inserisci utente admin se non esiste
	// La password inserita corrisponde all'hash bcrypt di "AdminPassword123!"
	passwordHash := "$2a$10$Jib3BfzrQ4mXe6GpzELNg.EZSfdMgCew1V46XJfYeSu6wPmvkzG8i"
	err = db.QueryRow(`
		INSERT INTO users (email, phone_number, password_hash, role)
		VALUES ('admin@agrireg.it', '+393331234567', $1, 'admin')
		ON CONFLICT (email) DO UPDATE SET phone_number = EXCLUDED.phone_number
		RETURNING id
	`, passwordHash).Scan(&userID)
	if err != nil {
		err = db.QueryRow("SELECT id FROM users WHERE email = 'admin@agrireg.it'").Scan(&userID)
		if err != nil {
			return fmt.Errorf("failed to ensure admin user: %w", err)
		}
	}

	// 3. Associa l'utente all'azienda di esempio
	_, err = db.Exec(`
		INSERT INTO user_farms (user_id, farm_id)
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`, userID, farmID)
	if err != nil {
		return fmt.Errorf("failed to associate admin to sample farm: %w", err)
	}

	log.Println("Database seeded with admin user and sample farm successfully")
	return nil
}
