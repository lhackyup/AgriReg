package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"agrireg/backend/database"
)

func getMCPOAuthClientCreds() (string, string, bool) {
	clientID := strings.TrimSpace(os.Getenv("MCP_OAUTH_CLIENT_ID"))
	clientSecret := strings.TrimSpace(os.Getenv("MCP_OAUTH_CLIENT_SECRET"))
	if clientID == "" || clientSecret == "" {
		return "", "", false
	}
	return clientID, clientSecret, true
}

func getExternalBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if xfProto := strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")); xfProto != "" {
		scheme = strings.Split(xfProto, ",")[0]
	}
	host := r.Host
	if xfHost := strings.TrimSpace(r.Header.Get("X-Forwarded-Host")); xfHost != "" {
		host = strings.Split(xfHost, ",")[0]
	}
	return scheme + "://" + host
}

func isValidOAuthRedirectURI(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" {
		return false
	}
	if u.Scheme == "https" {
		return true
	}
	host := strings.ToLower(u.Hostname())
	return u.Scheme == "http" && (host == "localhost" || host == "127.0.0.1")
}

func normalizeOAuthScope(raw string) string {
	if strings.Contains(raw, "read_only") && !strings.Contains(raw, "read_write") {
		return "read_only"
	}
	return "read_write"
}

// HandleMCPOAuthProtectedResource serves RFC 9728 Protected Resource Metadata
func HandleMCPOAuthProtectedResource(w http.ResponseWriter, r *http.Request) {
	base := getExternalBaseURL(r)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"resource":                 base + "/mcp",
		"authorization_servers":    []string{base},
		"scopes_supported":         []string{"read_only", "read_write"},
		"bearer_methods_supported": []string{"header"},
	})
}

// HandleMCPOAuthMetadata serves RFC 8414 Authorization Server Metadata
func HandleMCPOAuthMetadata(w http.ResponseWriter, r *http.Request) {
	base := getExternalBaseURL(r)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"issuer":                                base,
		"authorization_endpoint":                base + "/oauth/authorize",
		"token_endpoint":                        base + "/oauth/token",
		"response_types_supported":              []string{"code"},
		"grant_types_supported":                 []string{"authorization_code", "refresh_token"},
		"token_endpoint_auth_methods_supported": []string{"client_secret_post", "client_secret_basic"},
		"code_challenge_methods_supported":      []string{"S256", "plain"},
		"scopes_supported":                      []string{"read_only", "read_write"},
	})
}

var oauthAuthorizeTmpl = template.Must(template.New("oauth_authorize").Parse(`<!DOCTYPE html>
<html lang="it">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Autorizza AgriReg MCP</title>
  <style>
    body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #f0fdf4; color: #1e293b; margin: 0; padding: 24px; display: flex; min-height: 100vh; align-items: center; justify-content: center; box-sizing: border-box; }
    .card { background: #ffffff; border: 1px solid #bbf7d0; border-radius: 16px; max-width: 440px; width: 100%; padding: 28px; box-shadow: 0 10px 30px rgba(22, 101, 52, 0.08); }
    .brand { display: flex; align-items: center; gap: 10px; font-weight: 800; font-size: 20px; color: #166534; margin-bottom: 8px; }
    .sub { font-size: 13.5px; color: #475569; margin-bottom: 20px; line-height: 1.45; }
    .meta { background: #f8fafc; border: 1px solid #e2e8f0; border-radius: 10px; padding: 12px; font-size: 12.5px; color: #334155; margin-bottom: 18px; word-break: break-all; }
    .err { background: #fef2f2; border: 1px solid #fecaca; color: #b91c1c; padding: 10px 12px; border-radius: 8px; font-size: 13px; margin-bottom: 14px; }
    label { display: block; font-size: 13px; font-weight: 600; margin-bottom: 5px; color: #334155; }
    input, select { width: 100%; padding: 10px 12px; border: 1px solid #cbd5e1; border-radius: 8px; font-size: 14px; box-sizing: border-box; margin-bottom: 14px; }
    input:focus, select:focus { outline: none; border-color: #16a34a; box-shadow: 0 0 0 3px rgba(22, 163, 74, 0.15); }
    button { width: 100%; padding: 11px 16px; background: #16a34a; color: #fff; border: none; border-radius: 10px; font-size: 15px; font-weight: 700; cursor: pointer; }
    button:hover { background: #15803d; }
  </style>
</head>
<body>
  <div class="card">
    <div class="brand">🌱 AgriReg MCP</div>
    <div class="sub">Accedi con il tuo account AgriReg per autorizzare il connettore esterno ad accedere ai dati della tua azienda.</div>
    <div class="meta">
      <div><strong>Client ID:</strong> {{.ClientID}}</div>
      <div><strong>Redirect:</strong> {{.RedirectURI}}</div>
    </div>
    {{if .Error}}
      <div class="err">{{.Error}}</div>
    {{end}}
    <form method="POST" action="/oauth/authorize">
      <input type="hidden" name="client_id" value="{{.ClientID}}" />
      <input type="hidden" name="redirect_uri" value="{{.RedirectURI}}" />
      <input type="hidden" name="state" value="{{.State}}" />
      <input type="hidden" name="code_challenge" value="{{.CodeChallenge}}" />
      <input type="hidden" name="code_challenge_method" value="{{.CodeChallengeMethod}}" />
      <label for="email">Email AgriReg</label>
      <input id="email" name="email" type="email" required value="{{.Email}}" autocomplete="username" />
      <label for="password">Password</label>
      <input id="password" name="password" type="password" required autocomplete="current-password" />
      <label for="scope">Permessi concessi</label>
      <select id="scope" name="scope">
        <option value="read_write" {{if eq .Scope "read_write"}}selected{{end}}>Lettura e Scrittura (read_write)</option>
        <option value="read_only" {{if eq .Scope "read_only"}}selected{{end}}>Solo Lettura (read_only)</option>
      </select>
      <button type="submit">Autorizza e Connetti</button>
    </form>
  </div>
</body>
</html>`))

// HandleMCPOAuthAuthorize implements OAuth 2.0 Authorization Endpoint (GET form + POST consent/login)
func HandleMCPOAuthAuthorize(w http.ResponseWriter, r *http.Request) {
	expectedClientID, _, ok := getMCPOAuthClientCreds()
	if !ok {
		writeError(w, http.StatusServiceUnavailable, "MCP OAuth is not configured on this server (missing MCP_OAUTH_CLIENT_ID / MCP_OAUTH_CLIENT_SECRET)")
		return
	}

	if r.Method == http.MethodGet {
		q := r.URL.Query()
		clientID := strings.TrimSpace(q.Get("client_id"))
		redirectURI := strings.TrimSpace(q.Get("redirect_uri"))
		responseType := strings.TrimSpace(q.Get("response_type"))
		if responseType != "" && responseType != "code" {
			writeError(w, http.StatusBadRequest, "Unsupported response_type (must be code)")
			return
		}
		if subtle.ConstantTimeCompare([]byte(clientID), []byte(expectedClientID)) != 1 {
			writeError(w, http.StatusBadRequest, "Invalid client_id")
			return
		}
		if !isValidOAuthRedirectURI(redirectURI) {
			writeError(w, http.StatusBadRequest, "Invalid redirect_uri")
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = oauthAuthorizeTmpl.Execute(w, map[string]interface{}{
			"ClientID":            clientID,
			"RedirectURI":         redirectURI,
			"State":               q.Get("state"),
			"Scope":               normalizeOAuthScope(q.Get("scope")),
			"CodeChallenge":       q.Get("code_challenge"),
			"CodeChallengeMethod": q.Get("code_challenge_method"),
			"Email":               "",
			"Error":               "",
		})
		return
	}

	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	if err := r.ParseForm(); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid form body")
		return
	}

	clientID := strings.TrimSpace(r.FormValue("client_id"))
	redirectURI := strings.TrimSpace(r.FormValue("redirect_uri"))
	state := r.FormValue("state")
	scope := normalizeOAuthScope(r.FormValue("scope"))
	codeChallenge := strings.TrimSpace(r.FormValue("code_challenge"))
	codeChallengeMethod := strings.TrimSpace(r.FormValue("code_challenge_method"))
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	password := r.FormValue("password")

	if subtle.ConstantTimeCompare([]byte(clientID), []byte(expectedClientID)) != 1 || !isValidOAuthRedirectURI(redirectURI) {
		writeError(w, http.StatusBadRequest, "Invalid client_id or redirect_uri")
		return
	}

	renderError := func(msg string) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusUnauthorized)
		_ = oauthAuthorizeTmpl.Execute(w, map[string]interface{}{
			"ClientID":            clientID,
			"RedirectURI":         redirectURI,
			"State":               state,
			"Scope":               scope,
			"CodeChallenge":       codeChallenge,
			"CodeChallengeMethod": codeChallengeMethod,
			"Email":               email,
			"Error":               msg,
		})
	}

	clientIP := getClientIP(r)
	rateLimitKey := clientIP + ":" + email
	if !defaultLoginLimiter.IsAllowed(rateLimitKey) {
		renderError("Troppi tentativi falliti. Riprova tra 15 minuti.")
		return
	}

	db := database.DB
	var userID, passwordHash, role string
	var isApproved bool
	err := db.QueryRow(`SELECT id, password_hash, role, is_approved FROM users WHERE email = $1`, email).Scan(&userID, &passwordHash, &role, &isApproved)
	if err != nil || !CheckPasswordHash(password, passwordHash) {
		defaultLoginLimiter.RecordFailure(rateLimitKey)
		renderError("Email o password non validi.")
		return
	}
	defaultLoginLimiter.RecordSuccess(rateLimitKey)

	if !isApproved {
		renderError("Il tuo account è in attesa di approvazione.")
		return
	}
	if role == "admin" {
		renderError("Gli account admin di sistema non possono autorizzare token MCP.")
		return
	}
	if role == "read_only" {
		scope = "read_only"
	}

	codeBytes := make([]byte, 32)
	if _, err := rand.Read(codeBytes); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to generate authorization code")
		return
	}
	rawCode := hex.EncodeToString(codeBytes)
	codeHash := hashMCPToken(rawCode)

	_, err = db.Exec(`
		INSERT INTO mcp_oauth_codes (code_hash, client_id, user_id, redirect_uri, scope, code_challenge, code_challenge_method, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, codeHash, clientID, userID, redirectURI, scope, codeChallenge, codeChallengeMethod, time.Now().Add(5*time.Minute))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to store authorization code")
		return
	}

	target, _ := url.Parse(redirectURI)
	q := target.Query()
	q.Set("code", rawCode)
	if state != "" {
		q.Set("state", state)
	}
	target.RawQuery = q.Encode()
	http.Redirect(w, r, target.String(), http.StatusFound)
}

func extractOAuthClientAuth(r *http.Request, bodyClientID, bodyClientSecret string) (string, string) {
	if auth := r.Header.Get("Authorization"); strings.HasPrefix(auth, "Basic ") {
		raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(auth, "Basic "))
		if err == nil {
			parts := strings.SplitN(string(raw), ":", 2)
			if len(parts) == 2 {
				id, _ := url.QueryUnescape(parts[0])
				sec, _ := url.QueryUnescape(parts[1])
				return id, sec
			}
		}
	}
	return strings.TrimSpace(bodyClientID), strings.TrimSpace(bodyClientSecret)
}

func verifyPKCE(verifier, challenge, method string) bool {
	if challenge == "" {
		return true
	}
	if verifier == "" {
		return false
	}
	switch strings.ToUpper(method) {
	case "S256":
		sum := sha256.Sum256([]byte(verifier))
		encoded := base64.RawURLEncoding.EncodeToString(sum[:])
		return subtle.ConstantTimeCompare([]byte(encoded), []byte(challenge)) == 1
	case "", "PLAIN":
		return subtle.ConstantTimeCompare([]byte(verifier), []byte(challenge)) == 1
	default:
		return false
	}
}

func writeOAuthError(w http.ResponseWriter, status int, code, desc string) {
	writeJSON(w, status, map[string]string{
		"error":             code,
		"error_description": desc,
	})
}

// HandleMCPOAuthToken implements OAuth 2.0 Token Endpoint (authorization_code & refresh_token)
func HandleMCPOAuthToken(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != http.MethodPost {
		writeOAuthError(w, http.StatusMethodNotAllowed, "invalid_request", "Method must be POST")
		return
	}

	expectedClientID, expectedClientSecret, ok := getMCPOAuthClientCreds()
	if !ok {
		writeOAuthError(w, http.StatusServiceUnavailable, "server_error", "MCP OAuth is not configured on this server")
		return
	}

	var grantType, code, redirectURI, codeVerifier, refreshToken, bodyClientID, bodyClientSecret string
	ct := strings.ToLower(r.Header.Get("Content-Type"))
	if strings.Contains(ct, "application/json") {
		var body struct {
			GrantType    string `json:"grant_type"`
			Code         string `json:"code"`
			RedirectURI  string `json:"redirect_uri"`
			CodeVerifier string `json:"code_verifier"`
			RefreshToken string `json:"refresh_token"`
			ClientID     string `json:"client_id"`
			ClientSecret string `json:"client_secret"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeOAuthError(w, http.StatusBadRequest, "invalid_request", "Invalid JSON body")
			return
		}
		grantType, code, redirectURI, codeVerifier, refreshToken, bodyClientID, bodyClientSecret =
			body.GrantType, body.Code, body.RedirectURI, body.CodeVerifier, body.RefreshToken, body.ClientID, body.ClientSecret
	} else {
		if err := r.ParseForm(); err != nil {
			writeOAuthError(w, http.StatusBadRequest, "invalid_request", "Invalid form body")
			return
		}
		grantType = r.FormValue("grant_type")
		code = r.FormValue("code")
		redirectURI = r.FormValue("redirect_uri")
		codeVerifier = r.FormValue("code_verifier")
		refreshToken = r.FormValue("refresh_token")
		bodyClientID = r.FormValue("client_id")
		bodyClientSecret = r.FormValue("client_secret")
	}

	clientID, clientSecret := extractOAuthClientAuth(r, bodyClientID, bodyClientSecret)
	if subtle.ConstantTimeCompare([]byte(clientID), []byte(expectedClientID)) != 1 ||
		subtle.ConstantTimeCompare([]byte(clientSecret), []byte(expectedClientSecret)) != 1 {
		writeOAuthError(w, http.StatusUnauthorized, "invalid_client", "Invalid client_id or client_secret")
		return
	}

	db := database.DB

	switch grantType {
	case "authorization_code":
		if strings.TrimSpace(code) == "" {
			writeOAuthError(w, http.StatusBadRequest, "invalid_request", "Missing code")
			return
		}
		var storedClientID, userID, storedRedirectURI, scope string
		var codeChallenge, codeChallengeMethod sql.NullString
		var expiresAt time.Time
		err := db.QueryRow(`
			DELETE FROM mcp_oauth_codes
			WHERE code_hash = $1
			RETURNING client_id, user_id, redirect_uri, scope, code_challenge, code_challenge_method, expires_at
		`, hashMCPToken(strings.TrimSpace(code))).Scan(&storedClientID, &userID, &storedRedirectURI, &scope, &codeChallenge, &codeChallengeMethod, &expiresAt)
		if err != nil {
			writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "Invalid or already used authorization code")
			return
		}
		if time.Now().After(expiresAt) || storedClientID != clientID {
			writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "Authorization code expired or client mismatch")
			return
		}
		if redirectURI != "" && redirectURI != storedRedirectURI {
			writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "redirect_uri mismatch")
			return
		}
		if !verifyPKCE(codeVerifier, codeChallenge.String, codeChallengeMethod.String) {
			writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "Invalid code_verifier")
			return
		}

		accBytes := make([]byte, 32)
		refBytes := make([]byte, 32)
		if _, err := rand.Read(accBytes); err != nil {
			writeOAuthError(w, http.StatusInternalServerError, "server_error", "Token generation failed")
			return
		}
		if _, err := rand.Read(refBytes); err != nil {
			writeOAuthError(w, http.StatusInternalServerError, "server_error", "Refresh token generation failed")
			return
		}
		rawAccess := "agri_mcp_" + hex.EncodeToString(accBytes)
		rawRefresh := "agri_rt_" + hex.EncodeToString(refBytes)
		expiresIn := 30 * 24 * 60 * 60 // 30 days
		expTime := time.Now().Add(time.Duration(expiresIn) * time.Second)

		_, err = db.Exec(`
			INSERT INTO mcp_tokens (user_id, name, token_prefix, token_hash, refresh_token_hash, scope, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`, userID, "OAuth ("+clientID+")", rawAccess[:16], hashMCPToken(rawAccess), hashMCPToken(rawRefresh), scope, expTime)
		if err != nil {
			writeOAuthError(w, http.StatusInternalServerError, "server_error", "Failed to persist token")
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"access_token":  rawAccess,
			"token_type":    "Bearer",
			"expires_in":    expiresIn,
			"refresh_token": rawRefresh,
			"scope":         scope,
		})

	case "refresh_token":
		if strings.TrimSpace(refreshToken) == "" {
			writeOAuthError(w, http.StatusBadRequest, "invalid_request", "Missing refresh_token")
			return
		}
		var tokenID, scope string
		err := db.QueryRow(`
			SELECT id, scope FROM mcp_tokens
			WHERE refresh_token_hash = $1 AND revoked_at IS NULL
		`, hashMCPToken(strings.TrimSpace(refreshToken))).Scan(&tokenID, &scope)
		if err != nil {
			writeOAuthError(w, http.StatusBadRequest, "invalid_grant", "Invalid or revoked refresh_token")
			return
		}

		accBytes := make([]byte, 32)
		refBytes := make([]byte, 32)
		_, _ = rand.Read(accBytes)
		_, _ = rand.Read(refBytes)
		rawAccess := "agri_mcp_" + hex.EncodeToString(accBytes)
		rawRefresh := "agri_rt_" + hex.EncodeToString(refBytes)
		expiresIn := 30 * 24 * 60 * 60
		expTime := time.Now().Add(time.Duration(expiresIn) * time.Second)

		_, err = db.Exec(`
			UPDATE mcp_tokens
			SET token_prefix = $1, token_hash = $2, refresh_token_hash = $3, expires_at = $4
			WHERE id = $5
		`, rawAccess[:16], hashMCPToken(rawAccess), hashMCPToken(rawRefresh), expTime, tokenID)
		if err != nil {
			writeOAuthError(w, http.StatusInternalServerError, "server_error", "Failed to rotate token")
			return
		}

		writeJSON(w, http.StatusOK, map[string]interface{}{
			"access_token":  rawAccess,
			"token_type":    "Bearer",
			"expires_in":    expiresIn,
			"refresh_token": rawRefresh,
			"scope":         scope,
		})

	default:
		writeOAuthError(w, http.StatusBadRequest, "unsupported_grant_type", "Supported: authorization_code, refresh_token")
	}
}
