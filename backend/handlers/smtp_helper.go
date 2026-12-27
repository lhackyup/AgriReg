package handlers

import (
	"crypto/tls"
	"database/sql"
	"fmt"
	"log"
	"net/smtp"
	"os"
	"strconv"
	"strings"
)

type SMTPSettings struct {
	Enabled  bool
	Host     string
	Port     int
	User     string
	Password string
	From     string
	Security string // ssl, tls, none
	AppURL   string // App base URL for verification link
}

func GetSMTPSettings(db *sql.DB) (SMTPSettings, error) {
	var settings SMTPSettings
	
	// Read keys from import_metadata
	rows, err := db.Query(`
		SELECT key, value FROM import_metadata 
		WHERE key IN (
			'email_verification_enabled', 'smtp_host', 'smtp_port', 
			'smtp_user', 'smtp_password', 'smtp_from', 'smtp_security', 'app_url_base'
		)
	`)
	if err != nil {
		return settings, err
	}
	defer rows.Close()

	for rows.Next() {
		var key, val string
		if err := rows.Scan(&key, &val); err == nil {
			switch key {
			case "email_verification_enabled":
				settings.Enabled = val == "true"
			case "smtp_host":
				settings.Host = val
			case "smtp_port":
				settings.Port, _ = strconv.Atoi(val)
			case "smtp_user":
				settings.User = val
			case "smtp_password":
				if decrypted, err := DecryptSecret(val); err == nil {
					settings.Password = decrypted
				} else {
					log.Printf("Warning: failed to decrypt smtp_password: %v", err)
					settings.Password = val
				}
			case "smtp_from":
				settings.From = val
			case "smtp_security":
				settings.Security = val
			case "app_url_base":
				settings.AppURL = val
			}
		}
	}

	if settings.AppURL == "" {
		settings.AppURL = "http://localhost:8080"
	}
	return settings, nil
}

func SendVerificationEmail(db *sql.DB, toEmail, token string) error {
	settings, err := GetSMTPSettings(db)
	if err != nil {
		return fmt.Errorf("failed to get SMTP settings: %w", err)
	}

	link := fmt.Sprintf("%s/api/v1/auth/verify?token=%s", settings.AppURL, token)

	// Only log the full verification link with secret token outside production
	if strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV"))) != "production" {
		log.Printf("[EMAIL SENDER] Verification link for %s: %s", toEmail, link)
	} else {
		log.Printf("[EMAIL SENDER] Verification email queued for %s (link redacted in production)", toEmail)
	}

	if !settings.Enabled {
		return nil
	}

	subject := "Verify your AgriReg email address"
	body := fmt.Sprintf("Hello,\n\nThank you for registering at AgriReg. Please verify your email address by clicking the link below:\n\n%s\n\nThis link will expire in 24 hours.\n\nBest regards,\nAgriReg Team", link)

	// In self-hosted context, default to Italian if no other option
	subject = "Verifica il tuo indirizzo email AgriReg"
	body = fmt.Sprintf("Ciao,\n\nGrazie per esserti registrato su AgriReg. Per confermare il tuo indirizzo email ed attivare il tuo account, clicca sul link seguente:\n\n%s\n\nIl link scadrà tra 24 ore.\n\nCordiali saluti,\nIl team AgriReg", link)

	return DialAndSend(settings, toEmail, subject, body)
}

func getTLSConfig(host string) *tls.Config {
	insecureSkip := false
	if strings.ToLower(strings.TrimSpace(os.Getenv("SMTP_INSECURE_SKIP_VERIFY"))) == "true" {
		if strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV"))) == "production" {
			log.Println("SECURITY NOTICE: SMTP_INSECURE_SKIP_VERIFY is ignored in production. Enforcing TLS certificate verification.")
		} else {
			insecureSkip = true
			log.Println("SECURITY WARNING: SMTP TLS certificate validation is disabled via SMTP_INSECURE_SKIP_VERIFY (development mode only).")
		}
	}

	return &tls.Config{
		MinVersion:         tls.VersionTLS12,
		ServerName:         host,
		InsecureSkipVerify: insecureSkip, // #nosec G402 - strictly false by default, can only be enabled in development via explicit env var
	}
}

func DialAndSend(settings SMTPSettings, to, subject, body string) error {
	if settings.Host == "localhost" || settings.Host == "127.0.0.1" {
		log.Printf("[SMTP MOCK] Simulating email delivery to %s: Subject: %s", to, subject)
		return nil
	}

	addr := fmt.Sprintf("%s:%d", settings.Host, settings.Port)
	msg := []byte(fmt.Sprintf("To: %s\r\nSubject: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s", to, subject, body))

	var auth smtp.Auth
	if settings.User != "" || settings.Password != "" {
		auth = smtp.PlainAuth("", settings.User, settings.Password, settings.Host)
	}

	// SSL/TLS (typically port 465)
	if settings.Security == "ssl" || settings.Port == 465 {
		conn, err := tls.Dial("tcp", addr, getTLSConfig(settings.Host))
		if err != nil {
			return fmt.Errorf("tls connection failed: %w", err)
		}
		defer conn.Close()

		c, err := smtp.NewClient(conn, settings.Host)
		if err != nil {
			return fmt.Errorf("failed to create SMTP client: %w", err)
		}
		defer c.Close()

		if auth != nil {
			if err = c.Auth(auth); err != nil {
				return fmt.Errorf("smtp auth failed: %w", err)
			}
		}

		if err = c.Mail(settings.From); err != nil {
			return fmt.Errorf("smtp mail command failed: %w", err)
		}

		if err = c.Rcpt(to); err != nil {
			return fmt.Errorf("smtp rcpt command failed: %w", err)
		}

		w, err := c.Data()
		if err != nil {
			return fmt.Errorf("smtp data command failed: %w", err)
		}

		_, err = w.Write(msg)
		if err != nil {
			return fmt.Errorf("failed to write mail message: %w", err)
		}

		err = w.Close()
		if err != nil {
			return fmt.Errorf("failed to close mail message writer: %w", err)
		}

		return c.Quit()
	}

	// Plain or STARTTLS (port 587 or 25)
	if settings.Security == "tls" || settings.Port == 587 {
		c, err := smtp.Dial(addr)
		if err != nil {
			return fmt.Errorf("connection failed: %w", err)
		}
		defer c.Close()

		if err = c.StartTLS(getTLSConfig(settings.Host)); err != nil {
			return fmt.Errorf("starttls failed: %w", err)
		}

		if auth != nil {
			if err = c.Auth(auth); err != nil {
				return fmt.Errorf("auth failed: %w", err)
			}
		}

		if err = c.Mail(settings.From); err != nil {
			return fmt.Errorf("mail command failed: %w", err)
		}

		if err = c.Rcpt(to); err != nil {
			return fmt.Errorf("rcpt command failed: %w", err)
		}

		w, err := c.Data()
		if err != nil {
			return fmt.Errorf("data command failed: %w", err)
		}

		_, err = w.Write(msg)
		if err != nil {
			return fmt.Errorf("write body failed: %w", err)
		}

		err = w.Close()
		if err != nil {
			return fmt.Errorf("close writer failed: %w", err)
		}

		return c.Quit()
	}

	// Plain text without TLS
	err := smtp.SendMail(addr, auth, settings.From, []string{to}, msg)
	if err != nil {
		return fmt.Errorf("send mail failed: %w", err)
	}
	return nil
}
