package handlers

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// clientRecord keeps track of failed login attempts and lockout timestamp.
type clientRecord struct {
	attempts    int
	lastAttempt time.Time
	lockoutUntil time.Time
}

// LoginRateLimiter limits brute force login attacks.
type LoginRateLimiter struct {
	mu           sync.Mutex
	records      map[string]*clientRecord
	maxAttempts  int
	window       time.Duration
	lockoutTime  time.Duration
}

// Global default login rate limiter: 5 failed attempts within 5 minutes triggers a 15-minute lockout.
var defaultLoginLimiter = NewLoginRateLimiter(5, 5*time.Minute, 15*time.Minute)

// NewLoginRateLimiter creates a new rate limiter instance.
func NewLoginRateLimiter(maxAttempts int, window time.Duration, lockoutTime time.Duration) *LoginRateLimiter {
	limiter := &LoginRateLimiter{
		records:     make(map[string]*clientRecord),
		maxAttempts: maxAttempts,
		window:      window,
		lockoutTime: lockoutTime,
	}

	// Periodic cleanup of stale records every 10 minutes
	go func() {
		for {
			time.Sleep(10 * time.Minute)
			limiter.cleanup()
		}
	}()

	return limiter
}

// getIP extracts the client IP address from request headers or RemoteAddr.
func getClientIP(r *http.Request) string {
	// If behind a trusted reverse proxy
	xfwd := r.Header.Get("X-Forwarded-For")
	if xfwd != "" {
		parts := strings.Split(xfwd, ",")
		if len(parts) > 0 {
			ip := strings.TrimSpace(parts[0])
			if ip != "" {
				return ip
			}
		}
	}

	xreal := strings.TrimSpace(r.Header.Get("X-Real-IP"))
	if xreal != "" {
		return xreal
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// IsAllowed checks if requests for this key (IP + email/identifier) are currently allowed.
func (rl *LoginRateLimiter) IsAllowed(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	rec, exists := rl.records[key]
	if !exists {
		return true
	}

	now := time.Now()

	// Check if currently locked out
	if now.Before(rec.lockoutUntil) {
		return false
	}

	// Reset if outside the sliding window
	if now.Sub(rec.lastAttempt) > rl.window {
		rec.attempts = 0
	}

	return true
}

// RecordFailure records a failed login attempt for the key.
func (rl *LoginRateLimiter) RecordFailure(key string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	rec, exists := rl.records[key]
	if !exists {
		rec = &clientRecord{}
		rl.records[key] = rec
	}

	// Reset attempts if window passed
	if now.Sub(rec.lastAttempt) > rl.window {
		rec.attempts = 0
	}

	rec.attempts++
	rec.lastAttempt = now

	if rec.attempts >= rl.maxAttempts {
		rec.lockoutUntil = now.Add(rl.lockoutTime)
	}
}

// RecordSuccess clears failure records for the key on successful login.
func (rl *LoginRateLimiter) RecordSuccess(key string) {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	delete(rl.records, key)
}

func (rl *LoginRateLimiter) cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	for k, rec := range rl.records {
		if now.After(rec.lockoutUntil) && now.Sub(rec.lastAttempt) > rl.window {
			delete(rl.records, k)
		}
	}
}
