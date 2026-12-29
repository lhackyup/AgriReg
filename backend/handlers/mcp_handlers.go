package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"agrireg/backend/database"
	"agrireg/backend/models"
)

func hashMCPToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// HandleMCPTokens manages Personal Access Tokens for the MCP server (GET, POST, DELETE)
func HandleMCPTokens(w http.ResponseWriter, r *http.Request) {
	db := database.DB
	authUser, ok := GetUserFromContext(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	if authUser.Role == "admin" {
		writeError(w, http.StatusForbidden, "Forbidden: admin accounts cannot create or manage MCP tokens")
		return
	}

	switch r.Method {
	case http.MethodGet:
		rows, err := db.Query(`
			SELECT id, user_id, farm_id, name, token_prefix, scope, expires_at, last_used_at, revoked_at, created_at
			FROM mcp_tokens
			WHERE user_id = $1
			ORDER BY created_at DESC
		`, authUser.UserID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		defer rows.Close()

		tokens := []models.McpToken{}
		for rows.Next() {
			var t models.McpToken
			var farmID sql.NullString
			var exp, lastUsed, revoked sql.NullTime
			if err := rows.Scan(&t.ID, &t.UserID, &farmID, &t.Name, &t.TokenPrefix, &t.Scope, &exp, &lastUsed, &revoked, &t.CreatedAt); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			t.FarmID = farmID.String
			if exp.Valid {
				t.ExpiresAt = exp.Time.Format("2006-01-02")
			}
			if lastUsed.Valid {
				t.LastUsedAt = lastUsed.Time.Format("2006-01-02 15:04")
			}
			if revoked.Valid {
				t.RevokedAt = revoked.Time.Format("2006-01-02 15:04")
			}
			tokens = append(tokens, t)
		}
		writeJSON(w, http.StatusOK, tokens)

	case http.MethodPost:
		var req struct {
			Name        string `json:"name"`
			FarmID      string `json:"farm_id"`
			Scope       string `json:"scope"`
			ExpiresDays int    `json:"expires_days"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "Invalid request body")
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		if req.Name == "" {
			writeError(w, http.StatusBadRequest, "Token name is required")
			return
		}
		if req.Scope != "read_write" {
			req.Scope = "read_only"
		}
		if authUser.Role == "read_only" {
			req.Scope = "read_only"
		}

		if strings.TrimSpace(req.FarmID) != "" {
			if _, err := checkFarmAccess(r, req.FarmID, []string{"admin", "owner", "operator", "read_only"}); err != nil {
				writeError(w, http.StatusForbidden, err.Error())
				return
			}
		}

		randBytes := make([]byte, 32)
		if _, err := rand.Read(randBytes); err != nil {
			writeError(w, http.StatusInternalServerError, "Failed to generate token")
			return
		}
		rawToken := "agri_mcp_" + hex.EncodeToString(randBytes)
		prefix := rawToken[:16]
		tokenHash := hashMCPToken(rawToken)

		var expPtr interface{} = nil
		var expStr string
		if req.ExpiresDays > 0 {
			expTime := time.Now().AddDate(0, 0, req.ExpiresDays)
			expPtr = expTime
			expStr = expTime.Format("2006-01-02")
		}

		var out models.McpToken
		out.UserID = authUser.UserID
		out.FarmID = strings.TrimSpace(req.FarmID)
		out.Name = req.Name
		out.TokenPrefix = prefix
		out.Scope = req.Scope
		out.ExpiresAt = expStr
		out.RawToken = rawToken

		err := db.QueryRow(`
			INSERT INTO mcp_tokens (user_id, farm_id, name, token_prefix, token_hash, scope, expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id, created_at
		`, authUser.UserID, nullableUUID(req.FarmID), req.Name, prefix, tokenHash, req.Scope, expPtr).Scan(&out.ID, &out.CreatedAt)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, out)

	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		if id == "" {
			writeError(w, http.StatusBadRequest, "Missing id parameter")
			return
		}
		res, err := db.Exec("DELETE FROM mcp_tokens WHERE id = $1 AND user_id = $2", id, authUser.UserID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if aff, _ := res.RowsAffected(); aff == 0 {
			writeError(w, http.StatusNotFound, "Token not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
	}
}

// --- MCP JSON-RPC 2.0 Streamable HTTP Server ---

type mcpAuthContext struct {
	UserID         string
	Role           string
	Scope          string
	RestrictedFarm string
	AllowedFarmIDs map[string]bool
}

func authenticateMCPToken(r *http.Request) (*mcpAuthContext, error) {
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if !strings.HasPrefix(authHeader, "Bearer ") {
		return nil, fmt.Errorf("missing Bearer token")
	}
	raw := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
	if !strings.HasPrefix(raw, "agri_mcp_") {
		return nil, fmt.Errorf("invalid MCP token format")
	}

	db := database.DB
	hash := hashMCPToken(raw)
	var tokenID, userID, scope, role string
	var restrictedFarm sql.NullString
	var exp, revoked sql.NullTime

	err := db.QueryRow(`
		SELECT mt.id, mt.user_id, mt.farm_id, mt.scope, mt.expires_at, mt.revoked_at, u.role
		FROM mcp_tokens mt
		JOIN users u ON u.id = mt.user_id
		WHERE mt.token_hash = $1
	`, hash).Scan(&tokenID, &userID, &restrictedFarm, &scope, &exp, &revoked, &role)
	if err != nil {
		return nil, fmt.Errorf("invalid or unknown MCP token")
	}
	if role == "admin" {
		return nil, fmt.Errorf("MCP access is disabled for admin accounts")
	}
	if revoked.Valid {
		return nil, fmt.Errorf("MCP token has been revoked")
	}
	if exp.Valid && time.Now().After(exp.Time) {
		return nil, fmt.Errorf("MCP token has expired")
	}

	_, _ = db.Exec("UPDATE mcp_tokens SET last_used_at = NOW() WHERE id = $1", tokenID)

	allowed := make(map[string]bool)
	if restrictedFarm.Valid && restrictedFarm.String != "" {
		// Verify user still has access to that farm (or is admin)
		if role == "admin" {
			allowed[restrictedFarm.String] = true
		} else {
			var exists bool
			_ = db.QueryRow("SELECT EXISTS(SELECT 1 FROM user_farms WHERE user_id = $1 AND farm_id = $2)", userID, restrictedFarm.String).Scan(&exists)
			if exists {
				allowed[restrictedFarm.String] = true
			}
		}
	} else if role == "admin" {
		rows, err := db.Query("SELECT id FROM farms")
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var fid string
				if rows.Scan(&fid) == nil {
					allowed[fid] = true
				}
			}
		}
	} else {
		rows, err := db.Query("SELECT farm_id FROM user_farms WHERE user_id = $1", userID)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var fid string
				if rows.Scan(&fid) == nil {
					allowed[fid] = true
				}
			}
		}
	}

	return &mcpAuthContext{
		UserID:         userID,
		Role:           role,
		Scope:          scope,
		RestrictedFarm: restrictedFarm.String,
		AllowedFarmIDs: allowed,
	}, nil
}

func (c *mcpAuthContext) canReadFarm(farmID string) bool {
	return farmID != "" && c.AllowedFarmIDs[farmID]
}

func (c *mcpAuthContext) canWriteFarm(farmID string) bool {
	if c.Scope != "read_write" || c.Role == "read_only" {
		return false
	}
	return c.canReadFarm(farmID)
}

func (c *mcpAuthContext) resolveFarmID(provided string) (string, error) {
	if strings.TrimSpace(provided) != "" {
		if !c.canReadFarm(provided) {
			return "", fmt.Errorf("forbidden: no access to farm %s", provided)
		}
		return provided, nil
	}
	if c.RestrictedFarm != "" && c.canReadFarm(c.RestrictedFarm) {
		return c.RestrictedFarm, nil
	}
	if len(c.AllowedFarmIDs) == 1 {
		for fid := range c.AllowedFarmIDs {
			return fid, nil
		}
	}
	return "", fmt.Errorf("farm_id is required when token has access to multiple farms (call list_farms first)")
}

type mcpRPCRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type mcpRPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id,omitempty"`
	Result  interface{} `json:"result,omitempty"`
	Error   *mcpRPCError `json:"error,omitempty"`
}

type mcpRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type mcpToolDef struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"inputSchema"`
}

func writeMCPRPC(w http.ResponseWriter, id interface{}, result interface{}) {
	writeJSON(w, http.StatusOK, mcpRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	})
}

func writeMCPRPCError(w http.ResponseWriter, id interface{}, code int, msg string) {
	writeJSON(w, http.StatusOK, mcpRPCResponse{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &mcpRPCError{Code: code, Message: msg},
	})
}

func mcpToolText(data interface{}) map[string]interface{} {
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		b = []byte(fmt.Sprintf("%v", data))
	}
	return map[string]interface{}{
		"content": []map[string]interface{}{
			{
				"type": "text",
				"text": string(b),
			},
		},
	}
}

func mcpToolError(msg string) map[string]interface{} {
	return map[string]interface{}{
		"isError": true,
		"content": []map[string]interface{}{
			{
				"type": "text",
				"text": msg,
			},
		},
	}
}

func buildMCPTools(canWrite bool) []mcpToolDef {
	farmIDProp := map[string]interface{}{
		"type":        "string",
		"description": "UUID of the farm (optional if the token is scoped to a single farm).",
	}
	tools := []mcpToolDef{
		{
			Name:        "list_farms",
			Description: "List all farms accessible with this MCP token, including profile type (professional or hobbyist).",
			InputSchema: map[string]interface{}{"type": "object", "properties": map[string]interface{}{}},
		},
		{
			Name:        "list_plots",
			Description: "List land plots and active crops for a farm.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{"farm_id": farmIDProp},
			},
		},
		{
			Name:        "list_treatments",
			Description: "List pesticide treatments for a farm, including safety interval (safe_harvest_date) and compliance alerts.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"farm_id": farmIDProp,
					"limit":   map[string]interface{}{"type": "integer", "description": "Max records to return (default 50)."},
				},
			},
		},
		{
			Name:        "list_inventory",
			Description: "List pesticide purchases and stock for a farm.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{"farm_id": farmIDProp},
			},
		},
		{
			Name:        "list_harvests",
			Description: "List harvests and transformed products (e.g. olives -> olive oil, grapes -> wine) with calculated yield %.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"farm_id": farmIDProp,
					"year":    map[string]interface{}{"type": "string", "description": "Optional YYYY filter."},
				},
			},
		},
		{
			Name:        "list_agronomic_logs",
			Description: "List agronomic diary entries (fertilizations, tillage, pruning, irrigation, sowing, observations).",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"farm_id":  farmIDProp,
					"category": map[string]interface{}{"type": "string", "description": "Optional filter: fertilization, tillage, pruning, irrigation, sowing, observation."},
					"year":     map[string]interface{}{"type": "string", "description": "Optional YYYY filter."},
				},
			},
		},
		{
			Name:        "list_deadlines",
			Description: "List upcoming and expired deadlines for tractors (insurance, revision, service hours), sprayers (calibration), operators (licenses, medical, safety), and plot leases.",
			InputSchema: map[string]interface{}{
				"type":       "object",
				"properties": map[string]interface{}{"farm_id": farmIDProp},
			},
		},
		{
			Name:        "list_finances",
			Description: "List simplified farm finances (income, expenses, and auto-included machinery maintenance costs) with totals.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"farm_id": farmIDProp,
					"year":    map[string]interface{}{"type": "string", "description": "Optional YYYY filter."},
				},
			},
		},
		{
			Name:        "search_pesticides",
			Description: "Search the global pesticide reference catalog by commercial name, active substance, or registration number.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"query": map[string]interface{}{"type": "string", "description": "Search text."},
				},
				"required": []string{"query"},
			},
		},
		{
			Name:        "list_field_tasks",
			Description: "List operational field tasks / checklist items for the farm, optionally filtered by status or priority.",
			InputSchema: map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"farm_id":  farmIDProp,
					"status":   map[string]interface{}{"type": "string", "enum": []string{"todo", "in_progress", "completed"}},
					"priority": map[string]interface{}{"type": "string", "enum": []string{"high", "medium", "low"}},
				},
			},
		},
	}

	if canWrite {
		tools = append(tools,
			mcpToolDef{
				Name:        "add_agronomic_log",
				Description: "Add a new entry to the Agronomic Diary (fertilization, tillage, pruning, irrigation, sowing, observation).",
				InputSchema: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"farm_id":              farmIDProp,
						"log_date":             map[string]interface{}{"type": "string", "description": "YYYY-MM-DD (defaults to today)."},
						"category":             map[string]interface{}{"type": "string", "enum": []string{"fertilization", "tillage", "pruning", "irrigation", "sowing", "observation"}},
						"operation_name":       map[string]interface{}{"type": "string"},
						"plot_id":              map[string]interface{}{"type": "string"},
						"tractor_id":           map[string]interface{}{"type": "string"},
						"product_or_material":  map[string]interface{}{"type": "string"},
						"quantity":             map[string]interface{}{"type": "number"},
						"unit":                 map[string]interface{}{"type": "string"},
						"nitrogen_pct":         map[string]interface{}{"type": "number"},
						"fertilizer_type":      map[string]interface{}{"type": "string", "enum": []string{"organic", "mineral"}},
						"duration_hours":       map[string]interface{}{"type": "number"},
						"update_tractor_hours": map[string]interface{}{"type": "boolean"},
						"notes":                map[string]interface{}{"type": "string"},
					},
					"required": []string{"category", "operation_name"},
				},
			},
			mcpToolDef{
				Name:        "add_harvest",
				Description: "Record a harvest and optional transformation (e.g. olives -> olive oil) in the Harvest Register.",
				InputSchema: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"farm_id":                 farmIDProp,
						"harvest_date":            map[string]interface{}{"type": "string", "description": "YYYY-MM-DD (defaults to today)."},
						"crop_name":               map[string]interface{}{"type": "string"},
						"raw_quantity":            map[string]interface{}{"type": "number"},
						"raw_unit":                map[string]interface{}{"type": "string", "enum": []string{"kg", "quintali", "tonnellate", "cassette", "lt"}},
						"plot_id":                 map[string]interface{}{"type": "string"},
						"transformed_product":     map[string]interface{}{"type": "string"},
						"transformed_quantity":    map[string]interface{}{"type": "number"},
						"transformed_unit":        map[string]interface{}{"type": "string", "enum": []string{"kg", "lt", "bottiglie", "vasetti"}},
						"transformation_location": map[string]interface{}{"type": "string"},
						"lot_number":              map[string]interface{}{"type": "string"},
						"notes":                   map[string]interface{}{"type": "string"},
					},
					"required": []string{"crop_name", "raw_quantity"},
				},
			},
			mcpToolDef{
				Name:        "add_transaction",
				Description: "Add an expense or income entry to Simplified Farm Finances.",
				InputSchema: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"farm_id":          farmIDProp,
						"transaction_date": map[string]interface{}{"type": "string", "description": "YYYY-MM-DD (defaults to today)."},
						"transaction_type": map[string]interface{}{"type": "string", "enum": []string{"expense", "income"}},
						"category":         map[string]interface{}{"type": "string"},
						"description":      map[string]interface{}{"type": "string"},
						"amount_eur":       map[string]interface{}{"type": "number"},
						"plot_id":          map[string]interface{}{"type": "string"},
						"crop_name":        map[string]interface{}{"type": "string"},
						"counterparty":     map[string]interface{}{"type": "string"},
						"notes":            map[string]interface{}{"type": "string"},
					},
					"required": []string{"transaction_type", "category", "description", "amount_eur"},
				},
			},
			mcpToolDef{
				Name:        "add_maintenance",
				Description: "Log a machinery maintenance intervention (service, repair, inspection, insurance, calibration).",
				InputSchema: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"farm_id":              farmIDProp,
						"maintenance_date":     map[string]interface{}{"type": "string", "description": "YYYY-MM-DD (defaults to today)."},
						"tractor_id":           map[string]interface{}{"type": "string"},
						"sprayer_id":           map[string]interface{}{"type": "string"},
						"maintenance_type":     map[string]interface{}{"type": "string", "enum": []string{"service", "repair", "inspection", "insurance", "calibration"}},
						"description":          map[string]interface{}{"type": "string"},
						"hours_at_maintenance": map[string]interface{}{"type": "number"},
						"next_service_hours":   map[string]interface{}{"type": "number"},
						"next_due_date":        map[string]interface{}{"type": "string"},
						"cost_eur":             map[string]interface{}{"type": "number"},
						"provider":             map[string]interface{}{"type": "string"},
						"update_machinery":     map[string]interface{}{"type": "boolean"},
						"notes":                map[string]interface{}{"type": "string"},
					},
					"required": []string{"maintenance_type", "description"},
				},
			},
			mcpToolDef{
				Name:        "add_field_task",
				Description: "Add a new operational field task to the Field Tasks checklist.",
				InputSchema: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"farm_id":         farmIDProp,
						"task_number":     map[string]interface{}{"type": "integer", "description": "Optional sequential task number."},
						"title":           map[string]interface{}{"type": "string", "description": "Task title."},
						"category":        map[string]interface{}{"type": "string", "description": "Task category (e.g. Potatura, Manutenzione meccanica)."},
						"plot_id":         map[string]interface{}{"type": "string", "description": "Optional linked plot UUID."},
						"scope":           map[string]interface{}{"type": "string", "description": "Area or crop scope (e.g. Vigneto, Pollaio / Annessi)."},
						"priority":        map[string]interface{}{"type": "string", "enum": []string{"high", "medium", "low"}},
						"status":          map[string]interface{}{"type": "string", "enum": []string{"todo", "in_progress", "completed"}},
						"due_label":       map[string]interface{}{"type": "string", "description": "Seasonal or indicative due text (e.g. Entro fine gennaio)."},
						"due_date":        map[string]interface{}{"type": "string", "description": "Optional exact due date YYYY-MM-DD."},
						"tools_materials": map[string]interface{}{"type": "string", "description": "Tools and materials needed."},
						"notes":           map[string]interface{}{"type": "string", "description": "Operational description and notes."},
					},
					"required": []string{"title", "category"},
				},
			},
			mcpToolDef{
				Name:        "update_field_task",
				Description: "Update or complete an existing field task (partial updates supported; pass id and only the fields to change, e.g. status='completed' or agronomic_log_id).",
				InputSchema: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"farm_id":          farmIDProp,
						"id":               map[string]interface{}{"type": "string", "description": "UUID of the field task to update."},
						"task_number":      map[string]interface{}{"type": "integer"},
						"title":            map[string]interface{}{"type": "string"},
						"category":         map[string]interface{}{"type": "string"},
						"plot_id":          map[string]interface{}{"type": "string"},
						"agronomic_log_id": map[string]interface{}{"type": "string", "description": "Optional UUID of the linked Agronomic Diary entry."},
						"scope":            map[string]interface{}{"type": "string"},
						"priority":         map[string]interface{}{"type": "string", "enum": []string{"high", "medium", "low"}},
						"status":           map[string]interface{}{"type": "string", "enum": []string{"todo", "in_progress", "completed"}},
						"due_label":        map[string]interface{}{"type": "string"},
						"due_date":         map[string]interface{}{"type": "string", "description": "YYYY-MM-DD or empty string to clear."},
						"completed_at":     map[string]interface{}{"type": "string", "description": "YYYY-MM-DD (defaults to today when status becomes completed)."},
						"tools_materials":  map[string]interface{}{"type": "string"},
						"notes":            map[string]interface{}{"type": "string"},
					},
					"required": []string{"id"},
				},
			},
		)
	}
	return tools
}

// HandleMCP implements Streamable HTTP MCP (JSON-RPC 2.0) secured by Personal Access Tokens
func HandleMCP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	authCtx, err := authenticateMCPToken(r)
	if err != nil {
		w.Header().Set("WWW-Authenticate", `Bearer resource_metadata="`+getExternalBaseURL(r)+`/.well-known/oauth-protected-resource"`)
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}

	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Use POST for MCP JSON-RPC 2.0 requests")
		return
	}

	var req mcpRPCRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMCPRPCError(w, nil, -32700, "Parse error")
		return
	}

	if req.Method == "notifications/initialized" {
		w.WriteHeader(http.StatusAccepted)
		return
	}

	switch req.Method {
	case "initialize":
		writeMCPRPC(w, req.ID, map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities": map[string]interface{}{
				"tools": map[string]interface{}{},
			},
			"serverInfo": map[string]interface{}{
				"name":    "agrireg-mcp",
				"version": "1.0.0",
			},
		})
	case "ping":
		writeMCPRPC(w, req.ID, map[string]interface{}{})
	case "tools/list":
		canWrite := authCtx.Scope == "read_write" && authCtx.Role != "read_only"
		writeMCPRPC(w, req.ID, map[string]interface{}{
			"tools": buildMCPTools(canWrite),
		})
	case "tools/call":
		var params struct {
			Name      string                 `json:"name"`
			Arguments map[string]interface{} `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			writeMCPRPCError(w, req.ID, -32602, "Invalid params")
			return
		}
		if params.Arguments == nil {
			params.Arguments = map[string]interface{}{}
		}
		res := executeMCPTool(authCtx, params.Name, params.Arguments)
		writeMCPRPC(w, req.ID, res)
	default:
		writeMCPRPCError(w, req.ID, -32601, "Method not found")
	}
}

func strArg(args map[string]interface{}, key string) string {
	if v, ok := args[key]; ok && v != nil {
		if s, ok := v.(string); ok {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func floatArg(args map[string]interface{}, key string) float64 {
	if v, ok := args[key]; ok && v != nil {
		switch n := v.(type) {
		case float64:
			return n
		case int:
			return float64(n)
		}
	}
	return 0
}

func boolArg(args map[string]interface{}, key string) bool {
	if v, ok := args[key]; ok && v != nil {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return false
}

func executeMCPTool(authCtx *mcpAuthContext, name string, args map[string]interface{}) map[string]interface{} {
	db := database.DB

	switch name {
	case "list_farms":
		out := []map[string]interface{}{}
		for fid := range authCtx.AllowedFarmIDs {
			var cname, muni, ftype string
			var vat sql.NullString
			if err := db.QueryRow("SELECT company_name, municipality, COALESCE(farm_type, 'professional'), vat_number FROM farms WHERE id = $1", fid).Scan(&cname, &muni, &ftype, &vat); err == nil {
				out = append(out, map[string]interface{}{
					"id":           fid,
					"company_name": cname,
					"municipality": muni,
					"farm_type":    ftype,
					"vat_number":   vat.String,
				})
			}
		}
		return mcpToolText(out)

	case "list_plots":
		farmID, err := authCtx.resolveFarmID(strArg(args, "farm_id"))
		if err != nil {
			return mcpToolError(err.Error())
		}
		rows, err := db.Query("SELECT id, name, municipality, area_hectares, cultivation_regime, is_nitrate_vulnerable FROM plots WHERE farm_id = $1 ORDER BY name", farmID)
		if err != nil {
			return mcpToolError(err.Error())
		}
		defer rows.Close()
		out := []map[string]interface{}{}
		for rows.Next() {
			var id, pname, muni string
			var reg sql.NullString
			var area float64
			var zvn bool
			if rows.Scan(&id, &pname, &muni, &area, &reg, &zvn) == nil {
				out = append(out, map[string]interface{}{
					"id":                    id,
					"name":                  pname,
					"municipality":          muni,
					"area_hectares":         area,
					"cultivation_regime":    reg.String,
					"is_nitrate_vulnerable": zvn,
				})
			}
		}
		return mcpToolText(out)

	case "list_treatments":
		farmID, err := authCtx.resolveFarmID(strArg(args, "farm_id"))
		if err != nil {
			return mcpToolError(err.Error())
		}
		limit := int(floatArg(args, "limit"))
		if limit <= 0 || limit > 200 {
			limit = 50
		}
		rows, err := db.Query(`
			SELECT t.id, t.treatment_date, pl.name, p.commercial_name, t.total_quantity_used, t.target_pest, p.safety_interval_days, COALESCE(t.notes, '')
			FROM treatments t
			JOIN plots pl ON t.plot_id = pl.id
			JOIN pesticides p ON t.registration_number = p.registration_number
			WHERE t.farm_id = $1
			ORDER BY t.treatment_date DESC
			LIMIT $2
		`, farmID, limit)
		if err != nil {
			return mcpToolError(err.Error())
		}
		defer rows.Close()
		out := []map[string]interface{}{}
		for rows.Next() {
			var id, plotName, prodName, pest, notes string
			var tDate time.Time
			var qty float64
			var phi int
			if rows.Scan(&id, &tDate, &plotName, &prodName, &qty, &pest, &phi, &notes) == nil {
				out = append(out, map[string]interface{}{
					"id":                   id,
					"treatment_date":       tDate.Format("2006-01-02"),
					"plot_name":            plotName,
					"pesticide":            prodName,
					"total_quantity_used":  qty,
					"target_pest":          pest,
					"safety_interval_days": phi,
					"safe_harvest_date":    tDate.AddDate(0, 0, phi).Format("2006-01-02"),
					"notes":                notes,
				})
			}
		}
		return mcpToolText(out)

	case "list_inventory":
		farmID, err := authCtx.resolveFarmID(strArg(args, "farm_id"))
		if err != nil {
			return mcpToolError(err.Error())
		}
		rows, err := db.Query(`
			SELECT pu.id, pu.purchase_date, p.commercial_name, pu.purchased_quantity, pu.status, pu.expiration_date
			FROM purchases pu
			JOIN pesticides p ON pu.registration_number = p.registration_number
			WHERE pu.farm_id = $1
			ORDER BY pu.purchase_date DESC
		`, farmID)
		if err != nil {
			return mcpToolError(err.Error())
		}
		defer rows.Close()
		out := []map[string]interface{}{}
		for rows.Next() {
			var id, prod, status string
			var pDate time.Time
			var expDate sql.NullTime
			var qty float64
			if rows.Scan(&id, &pDate, &prod, &qty, &status, &expDate) == nil {
				expStr := ""
				if expDate.Valid {
					expStr = expDate.Time.Format("2006-01-02")
				}
				out = append(out, map[string]interface{}{
					"id":                 id,
					"purchase_date":      pDate.Format("2006-01-02"),
					"pesticide":          prod,
					"purchased_quantity": qty,
					"status":             status,
					"expiration_date":    expStr,
				})
			}
		}
		return mcpToolText(out)

	case "list_harvests":
		farmID, err := authCtx.resolveFarmID(strArg(args, "farm_id"))
		if err != nil {
			return mcpToolError(err.Error())
		}
		year := strArg(args, "year")
		rows, err := db.Query(`
			SELECT h.id, h.harvest_date, COALESCE(pl.name, ''), h.crop_name, h.raw_quantity, h.raw_unit,
			       COALESCE(h.transformed_product, ''), COALESCE(h.transformed_quantity, 0), COALESCE(h.transformed_unit, ''),
			       COALESCE(h.lot_number, ''), COALESCE(h.notes, '')
			FROM harvests h
			LEFT JOIN plots pl ON h.plot_id = pl.id
			WHERE h.farm_id = $1
			ORDER BY h.harvest_date DESC
		`, farmID)
		if err != nil {
			return mcpToolError(err.Error())
		}
		defer rows.Close()
		out := []map[string]interface{}{}
		for rows.Next() {
			var id, plotName, crop, rUnit, tProd, tUnit, lot, notes string
			var hDate time.Time
			var rQty, tQty float64
			if rows.Scan(&id, &hDate, &plotName, &crop, &rQty, &rUnit, &tProd, &tQty, &tUnit, &lot, &notes) == nil {
				ds := hDate.Format("2006-01-02")
				if year != "" && !strings.HasPrefix(ds, year) {
					continue
				}
				out = append(out, map[string]interface{}{
					"id":                   id,
					"harvest_date":         ds,
					"plot_name":            plotName,
					"crop_name":            crop,
					"raw_quantity":         rQty,
					"raw_unit":             rUnit,
					"transformed_product":  tProd,
					"transformed_quantity": tQty,
					"transformed_unit":     tUnit,
					"lot_number":           lot,
					"notes":                notes,
				})
			}
		}
		return mcpToolText(out)

	case "list_agronomic_logs":
		farmID, err := authCtx.resolveFarmID(strArg(args, "farm_id"))
		if err != nil {
			return mcpToolError(err.Error())
		}
		catFilter := strArg(args, "category")
		year := strArg(args, "year")
		rows, err := db.Query(`
			SELECT a.id, a.log_date, a.category, a.operation_name, COALESCE(pl.name, ''), COALESCE(a.product_or_material, ''),
			       COALESCE(a.quantity, 0), COALESCE(a.unit, ''), COALESCE(a.nitrogen_pct, 0), COALESCE(a.duration_hours, 0), COALESCE(a.notes, '')
			FROM agronomic_logs a
			LEFT JOIN plots pl ON a.plot_id = pl.id
			WHERE a.farm_id = $1
			ORDER BY a.log_date DESC
		`, farmID)
		if err != nil {
			return mcpToolError(err.Error())
		}
		defer rows.Close()
		out := []map[string]interface{}{}
		for rows.Next() {
			var id, cat, op, plotName, prod, unit, notes string
			var lDate time.Time
			var qty, nPct, hours float64
			if rows.Scan(&id, &lDate, &cat, &op, &plotName, &prod, &qty, &unit, &nPct, &hours, &notes) == nil {
				ds := lDate.Format("2006-01-02")
				if catFilter != "" && cat != catFilter {
					continue
				}
				if year != "" && !strings.HasPrefix(ds, year) {
					continue
				}
				out = append(out, map[string]interface{}{
					"id":                  id,
					"log_date":            ds,
					"category":            cat,
					"operation_name":      op,
					"plot_name":           plotName,
					"product_or_material": prod,
					"quantity":            qty,
					"unit":                unit,
					"nitrogen_pct":        nPct,
					"duration_hours":      hours,
					"notes":               notes,
				})
			}
		}
		return mcpToolText(out)

	case "list_deadlines":
		farmID, err := authCtx.resolveFarmID(strArg(args, "farm_id"))
		if err != nil {
			return mcpToolError(err.Error())
		}
		deadlines := []map[string]interface{}{}
		// Tractors
		if rows, err := db.Query("SELECT brand, model, insurance_expiration_date, next_revision_date, working_hours, next_service_hours FROM tractors WHERE farm_id = $1", farmID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var brand, model string
				var ins, rev sql.NullTime
				var wh, nsh sql.NullFloat64
				if rows.Scan(&brand, &model, &ins, &rev, &wh, &nsh) == nil {
					if ins.Valid {
						deadlines = append(deadlines, map[string]interface{}{"item": brand + " " + model, "type": "insurance", "due": ins.Time.Format("2006-01-02")})
					}
					if rev.Valid {
						deadlines = append(deadlines, map[string]interface{}{"item": brand + " " + model, "type": "revision", "due": rev.Time.Format("2006-01-02")})
					}
					if nsh.Valid && nsh.Float64 > 0 {
						deadlines = append(deadlines, map[string]interface{}{"item": brand + " " + model, "type": "service_hours", "working_hours": wh.Float64, "next_service_hours": nsh.Float64})
					}
				}
			}
		}
		// Operators
		if rows, err := db.Query("SELECT name, license_expiration_date, COALESCE(no_license_pfnpo, FALSE) FROM operators WHERE farm_id = $1", farmID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var oname string
				var licExp sql.NullTime
				var pfnpo bool
				if rows.Scan(&oname, &licExp, &pfnpo) == nil && !pfnpo && licExp.Valid {
					deadlines = append(deadlines, map[string]interface{}{"item": oname, "type": "pesticide_license", "due": licExp.Time.Format("2006-01-02")})
				}
			}
		}
		return mcpToolText(deadlines)

	case "list_finances":
		farmID, err := authCtx.resolveFarmID(strArg(args, "farm_id"))
		if err != nil {
			return mcpToolError(err.Error())
		}
		year := strArg(args, "year")
		entries := []map[string]interface{}{}
		var totIn, totOut float64

		if rows, err := db.Query("SELECT transaction_date, transaction_type, category, description, amount_eur FROM farm_transactions WHERE farm_id = $1 ORDER BY transaction_date DESC", farmID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var dt time.Time
				var ttype, cat, desc string
				var amt float64
				if rows.Scan(&dt, &ttype, &cat, &desc, &amt) == nil {
					ds := dt.Format("2006-01-02")
					if year != "" && !strings.HasPrefix(ds, year) {
						continue
					}
					if ttype == "income" {
						totIn += amt
					} else {
						totOut += amt
					}
					entries = append(entries, map[string]interface{}{"date": ds, "type": ttype, "category": cat, "description": desc, "amount_eur": amt})
				}
			}
		}
		if rows, err := db.Query("SELECT maintenance_date, description, COALESCE(cost_eur, 0) FROM machinery_maintenance WHERE farm_id = $1 AND COALESCE(cost_eur, 0) > 0", farmID); err == nil {
			defer rows.Close()
			for rows.Next() {
				var dt time.Time
				var desc string
				var amt float64
				if rows.Scan(&dt, &desc, &amt) == nil {
					ds := dt.Format("2006-01-02")
					if year != "" && !strings.HasPrefix(ds, year) {
						continue
					}
					totOut += amt
					entries = append(entries, map[string]interface{}{"date": ds, "type": "expense", "category": "maintenance", "description": desc, "amount_eur": amt})
				}
			}
		}
		return mcpToolText(map[string]interface{}{
			"total_income_eur":  totIn,
			"total_expense_eur": totOut,
			"net_margin_eur":    totIn - totOut,
			"entries":           entries,
		})

	case "search_pesticides":
		q := strArg(args, "query")
		if q == "" {
			return mcpToolError("query is required")
		}
		rows, err := db.Query(`
			SELECT registration_number, commercial_name, active_substances, safety_interval_days, COALESCE(revocation_date::text, '')
			FROM pesticides
			WHERE commercial_name ILIKE $1 OR active_substances ILIKE $1 OR CAST(registration_number AS TEXT) ILIKE $1
			ORDER BY commercial_name ASC
			LIMIT 20
		`, "%"+q+"%")
		if err != nil {
			return mcpToolError(err.Error())
		}
		defer rows.Close()
		out := []map[string]interface{}{}
		for rows.Next() {
			var reg, phi int
			var cname, subst, rev string
			if rows.Scan(&reg, &cname, &subst, &phi, &rev) == nil {
				out = append(out, map[string]interface{}{
					"registration_number":  reg,
					"commercial_name":      cname,
					"active_substances":    subst,
					"safety_interval_days": phi,
					"revocation_date":      rev,
				})
			}
		}
		return mcpToolText(out)

	// --- WRITE TOOLS ---
	case "list_field_tasks":
		farmID, err := authCtx.resolveFarmID(strArg(args, "farm_id"))
		if err != nil {
			return mcpToolError(err.Error())
		}
		query := `SELECT id, task_number, title, category, COALESCE(scope, ''), priority, status, COALESCE(due_label, ''), COALESCE(due_date::text, ''), COALESCE(tools_materials, ''), COALESCE(notes, ''), COALESCE(agronomic_log_id::text, '') FROM field_tasks WHERE farm_id = $1`
		qArgs := []interface{}{farmID}
		if st := strArg(args, "status"); st != "" {
			qArgs = append(qArgs, st)
			query += fmt.Sprintf(" AND status = $%d", len(qArgs))
		}
		if pr := strArg(args, "priority"); pr != "" {
			qArgs = append(qArgs, pr)
			query += fmt.Sprintf(" AND priority = $%d", len(qArgs))
		}
		query += " ORDER BY task_number ASC, created_at DESC"
		rows, err := db.Query(query, qArgs...)
		if err != nil {
			return mcpToolError(err.Error())
		}
		defer rows.Close()
		out := []map[string]interface{}{}
		for rows.Next() {
			var id, title, cat, scope, prio, status, dueLabel, dueDate, tools, notes, logID string
			var num int
			if rows.Scan(&id, &num, &title, &cat, &scope, &prio, &status, &dueLabel, &dueDate, &tools, &notes, &logID) == nil {
				out = append(out, map[string]interface{}{
					"id":               id,
					"task_number":      num,
					"title":            title,
					"category":         cat,
					"scope":            scope,
					"priority":         prio,
					"status":           status,
					"due_label":        dueLabel,
					"due_date":         dueDate,
					"tools_materials":  tools,
					"notes":            notes,
					"agronomic_log_id": logID,
				})
			}
		}
		return mcpToolText(out)

	case "add_agronomic_log":
		farmID, err := authCtx.resolveFarmID(strArg(args, "farm_id"))
		if err != nil {
			return mcpToolError(err.Error())
		}
		if !authCtx.canWriteFarm(farmID) {
			return mcpToolError("Forbidden: token does not have read_write permission for this farm")
		}
		logDateStr := strArg(args, "log_date")
		if logDateStr == "" {
			logDateStr = time.Now().Format("2006-01-02")
		}
		lDate, err := time.Parse("2006-01-02", logDateStr)
		if err != nil {
			return mcpToolError("Invalid log_date (must be YYYY-MM-DD)")
		}
		cat := strArg(args, "category")
		opName := strArg(args, "operation_name")
		if cat == "" || opName == "" {
			return mcpToolError("category and operation_name are required")
		}
		fertType := strArg(args, "fertilizer_type")
		if fertType == "" {
			fertType = "organic"
		}
		tractorID := strArg(args, "tractor_id")
		dur := floatArg(args, "duration_hours")
		var newID string
		err = db.QueryRow(`
			INSERT INTO agronomic_logs (farm_id, plot_id, tractor_id, log_date, category, operation_name, product_or_material, quantity, unit, nitrogen_pct, fertilizer_type, duration_hours, notes)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
			RETURNING id
		`, farmID, nullableUUID(strArg(args, "plot_id")), nullableUUID(tractorID), lDate, cat, opName, strArg(args, "product_or_material"), floatArg(args, "quantity"), strArg(args, "unit"), floatArg(args, "nitrogen_pct"), fertType, dur, strArg(args, "notes")).Scan(&newID)
		if err != nil {
			return mcpToolError(err.Error())
		}
		if boolArg(args, "update_tractor_hours") && tractorID != "" && dur > 0 {
			_, _ = db.Exec("UPDATE tractors SET working_hours = COALESCE(working_hours, 0) + $1 WHERE id = $2 AND farm_id = $3", dur, tractorID, farmID)
		}
		return mcpToolText(map[string]interface{}{"status": "created", "id": newID, "log_date": logDateStr, "operation_name": opName})

	case "add_harvest":
		farmID, err := authCtx.resolveFarmID(strArg(args, "farm_id"))
		if err != nil {
			return mcpToolError(err.Error())
		}
		if !authCtx.canWriteFarm(farmID) {
			return mcpToolError("Forbidden: token does not have read_write permission for this farm")
		}
		hDateStr := strArg(args, "harvest_date")
		if hDateStr == "" {
			hDateStr = time.Now().Format("2006-01-02")
		}
		hDate, err := time.Parse("2006-01-02", hDateStr)
		if err != nil {
			return mcpToolError("Invalid harvest_date (must be YYYY-MM-DD)")
		}
		crop := strArg(args, "crop_name")
		rawQty := floatArg(args, "raw_quantity")
		if crop == "" || rawQty <= 0 {
			return mcpToolError("crop_name and positive raw_quantity are required")
		}
		rawUnit := strArg(args, "raw_unit")
		if rawUnit == "" {
			rawUnit = "kg"
		}
		tUnit := strArg(args, "transformed_unit")
		if tUnit == "" {
			tUnit = "kg"
		}
		var newID string
		err = db.QueryRow(`
			INSERT INTO harvests (farm_id, plot_id, harvest_date, crop_name, raw_quantity, raw_unit, transformed_product, transformed_quantity, transformed_unit, transformation_location, lot_number, notes)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			RETURNING id
		`, farmID, nullableUUID(strArg(args, "plot_id")), hDate, crop, rawQty, rawUnit, strArg(args, "transformed_product"), floatArg(args, "transformed_quantity"), tUnit, strArg(args, "transformation_location"), strArg(args, "lot_number"), strArg(args, "notes")).Scan(&newID)
		if err != nil {
			return mcpToolError(err.Error())
		}
		return mcpToolText(map[string]interface{}{"status": "created", "id": newID, "harvest_date": hDateStr, "crop_name": crop})

	case "add_transaction":
		farmID, err := authCtx.resolveFarmID(strArg(args, "farm_id"))
		if err != nil {
			return mcpToolError(err.Error())
		}
		if !authCtx.canWriteFarm(farmID) {
			return mcpToolError("Forbidden: token does not have read_write permission for this farm")
		}
		tDateStr := strArg(args, "transaction_date")
		if tDateStr == "" {
			tDateStr = time.Now().Format("2006-01-02")
		}
		tDate, err := time.Parse("2006-01-02", tDateStr)
		if err != nil {
			return mcpToolError("Invalid transaction_date (must be YYYY-MM-DD)")
		}
		ttype := strArg(args, "transaction_type")
		cat := strArg(args, "category")
		desc := strArg(args, "description")
		amt := floatArg(args, "amount_eur")
		if (ttype != "expense" && ttype != "income") || cat == "" || desc == "" || amt <= 0 {
			return mcpToolError("transaction_type (expense/income), category, description and positive amount_eur are required")
		}
		var newID string
		err = db.QueryRow(`
			INSERT INTO farm_transactions (farm_id, plot_id, transaction_date, transaction_type, category, description, amount_eur, crop_name, counterparty, notes)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING id
		`, farmID, nullableUUID(strArg(args, "plot_id")), tDate, ttype, cat, desc, amt, strArg(args, "crop_name"), strArg(args, "counterparty"), strArg(args, "notes")).Scan(&newID)
		if err != nil {
			return mcpToolError(err.Error())
		}
		return mcpToolText(map[string]interface{}{"status": "created", "id": newID, "amount_eur": amt})

	case "add_maintenance":
		farmID, err := authCtx.resolveFarmID(strArg(args, "farm_id"))
		if err != nil {
			return mcpToolError(err.Error())
		}
		if !authCtx.canWriteFarm(farmID) {
			return mcpToolError("Forbidden: token does not have read_write permission for this farm")
		}
		mDateStr := strArg(args, "maintenance_date")
		if mDateStr == "" {
			mDateStr = time.Now().Format("2006-01-02")
		}
		mDate, err := time.Parse("2006-01-02", mDateStr)
		if err != nil {
			return mcpToolError("Invalid maintenance_date (must be YYYY-MM-DD)")
		}
		trID := strArg(args, "tractor_id")
		spID := strArg(args, "sprayer_id")
		mType := strArg(args, "maintenance_type")
		desc := strArg(args, "description")
		if (trID == "" && spID == "") || mType == "" || desc == "" {
			return mcpToolError("tractor_id or sprayer_id, maintenance_type, and description are required")
		}
		var nextDuePtr interface{} = nil
		if nd := strArg(args, "next_due_date"); nd != "" {
			d, err := time.Parse("2006-01-02", nd)
			if err != nil {
				return mcpToolError("Invalid next_due_date (must be YYYY-MM-DD)")
			}
			nextDuePtr = d
		}
		var newID string
		err = db.QueryRow(`
			INSERT INTO machinery_maintenance (farm_id, tractor_id, sprayer_id, maintenance_date, maintenance_type, description, hours_at_maintenance, next_service_hours, next_due_date, cost_eur, provider, notes)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			RETURNING id
		`, farmID, nullableUUID(trID), nullableUUID(spID), mDate, mType, desc, floatArg(args, "hours_at_maintenance"), floatArg(args, "next_service_hours"), nextDuePtr, floatArg(args, "cost_eur"), strArg(args, "provider"), strArg(args, "notes")).Scan(&newID)
		if err != nil {
			return mcpToolError(err.Error())
		}
		return mcpToolText(map[string]interface{}{"status": "created", "id": newID, "description": desc})

	case "add_field_task":
		farmID, err := authCtx.resolveFarmID(strArg(args, "farm_id"))
		if err != nil {
			return mcpToolError(err.Error())
		}
		if !authCtx.canWriteFarm(farmID) {
			return mcpToolError("Forbidden: token does not have read_write permission for this farm")
		}
		ft := models.FieldTask{
			FarmID:         farmID,
			PlotID:         strArg(args, "plot_id"),
			TaskNumber:     int(floatArg(args, "task_number")),
			Title:          strArg(args, "title"),
			Category:       strArg(args, "category"),
			Scope:          strArg(args, "scope"),
			Priority:       strArg(args, "priority"),
			Status:         strArg(args, "status"),
			DueLabel:       strArg(args, "due_label"),
			DueDate:        strArg(args, "due_date"),
			ToolsMaterials: strArg(args, "tools_materials"),
			Notes:          strArg(args, "notes"),
		}
		normalizeFieldTaskFields(&ft)
		if ft.Title == "" || ft.Category == "" {
			return mcpToolError("title and category are required")
		}
		dueDateVal, err := parseOptionalDate(ft.DueDate)
		if err != nil {
			return mcpToolError("Invalid due_date (must be YYYY-MM-DD)")
		}
		if ft.Status == "completed" {
			ft.CompletedAt = time.Now().Format("2006-01-02")
		}
		completedAtVal, _ := parseOptionalDate(ft.CompletedAt)
		if ft.TaskNumber <= 0 {
			var nextNum int
			_ = db.QueryRow("SELECT COALESCE(MAX(task_number), 0) + 1 FROM field_tasks WHERE farm_id = $1", farmID).Scan(&nextNum)
			ft.TaskNumber = nextNum
		}
		var newID string
		err = db.QueryRow(`
			INSERT INTO field_tasks (farm_id, plot_id, task_number, title, category, scope, priority, status, due_label, due_date, tools_materials, notes, completed_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
			RETURNING id
		`, farmID, nullableUUID(ft.PlotID), ft.TaskNumber, ft.Title, ft.Category, ft.Scope, ft.Priority, ft.Status, ft.DueLabel, dueDateVal, ft.ToolsMaterials, ft.Notes, completedAtVal).Scan(&newID)
		if err != nil {
			return mcpToolError(err.Error())
		}
		return mcpToolText(map[string]interface{}{"status": "created", "id": newID, "task_number": ft.TaskNumber, "title": ft.Title})

	case "update_field_task":
		farmID, err := authCtx.resolveFarmID(strArg(args, "farm_id"))
		if err != nil {
			return mcpToolError(err.Error())
		}
		if !authCtx.canWriteFarm(farmID) {
			return mcpToolError("Forbidden: token does not have read_write permission for this farm")
		}
		taskID := strArg(args, "id")
		if taskID == "" {
			return mcpToolError("id is required")
		}

		var ft models.FieldTask
		var plotID, logID, scope, dueLabel, tools, notes sql.NullString
		var taskNum sql.NullInt64
		var dueDate, completedAt sql.NullTime
		err = db.QueryRow(`
			SELECT id, farm_id, plot_id, agronomic_log_id, task_number, title, category, scope, priority, status, due_label, due_date, tools_materials, notes, completed_at
			FROM field_tasks WHERE id = $1 AND farm_id = $2
		`, taskID, farmID).Scan(
			&ft.ID, &ft.FarmID, &plotID, &logID, &taskNum, &ft.Title, &ft.Category,
			&scope, &ft.Priority, &ft.Status, &dueLabel, &dueDate, &tools, &notes, &completedAt,
		)
		if err != nil {
			if err == sql.ErrNoRows {
				return mcpToolError("Field task not found for this farm")
			}
			return mcpToolError(err.Error())
		}
		ft.PlotID = plotID.String
		ft.AgronomicLogID = logID.String
		if taskNum.Valid {
			ft.TaskNumber = int(taskNum.Int64)
		}
		ft.Scope = scope.String
		ft.DueLabel = dueLabel.String
		if dueDate.Valid {
			ft.DueDate = dueDate.Time.Format("2006-01-02")
		}
		ft.ToolsMaterials = tools.String
		ft.Notes = notes.String
		if completedAt.Valid {
			ft.CompletedAt = completedAt.Time.Format("2006-01-02")
		}

		hasArg := func(k string) bool {
			if args == nil {
				return false
			}
			_, ok := args[k]
			return ok
		}
		if hasArg("plot_id") {
			ft.PlotID = strArg(args, "plot_id")
		}
		if hasArg("agronomic_log_id") {
			ft.AgronomicLogID = strArg(args, "agronomic_log_id")
		}
		if hasArg("task_number") {
			ft.TaskNumber = int(floatArg(args, "task_number"))
		}
		if hasArg("title") {
			ft.Title = strArg(args, "title")
		}
		if hasArg("category") {
			ft.Category = strArg(args, "category")
		}
		if hasArg("scope") {
			ft.Scope = strArg(args, "scope")
		}
		if hasArg("priority") {
			ft.Priority = strArg(args, "priority")
		}
		if hasArg("status") {
			ft.Status = strArg(args, "status")
		}
		if hasArg("due_label") {
			ft.DueLabel = strArg(args, "due_label")
		}
		if hasArg("due_date") {
			ft.DueDate = strArg(args, "due_date")
		}
		if hasArg("tools_materials") {
			ft.ToolsMaterials = strArg(args, "tools_materials")
		}
		if hasArg("notes") {
			ft.Notes = strArg(args, "notes")
		}
		if hasArg("completed_at") {
			ft.CompletedAt = strArg(args, "completed_at")
		}

		normalizeFieldTaskFields(&ft)
		if ft.Title == "" || ft.Category == "" {
			return mcpToolError("title and category cannot be empty")
		}
		dueDateVal, err := parseOptionalDate(ft.DueDate)
		if err != nil {
			return mcpToolError("Invalid due_date (must be YYYY-MM-DD)")
		}
		if ft.Status == "completed" && strings.TrimSpace(ft.CompletedAt) == "" {
			ft.CompletedAt = time.Now().Format("2006-01-02")
		} else if ft.Status != "completed" {
			ft.CompletedAt = ""
		}
		completedAtVal, err := parseOptionalDate(ft.CompletedAt)
		if err != nil {
			return mcpToolError("Invalid completed_at (must be YYYY-MM-DD)")
		}

		_, err = db.Exec(`
			UPDATE field_tasks
			SET plot_id = $1, agronomic_log_id = $2, task_number = $3, title = $4, category = $5,
			    scope = $6, priority = $7, status = $8, due_label = $9, due_date = $10,
			    tools_materials = $11, notes = $12, completed_at = $13
			WHERE id = $14 AND farm_id = $15
		`, nullableUUID(ft.PlotID), nullableUUID(ft.AgronomicLogID), ft.TaskNumber, ft.Title, ft.Category, ft.Scope, ft.Priority, ft.Status, ft.DueLabel, dueDateVal, ft.ToolsMaterials, ft.Notes, completedAtVal, ft.ID, ft.FarmID)
		if err != nil {
			return mcpToolError(err.Error())
		}
		return mcpToolText(map[string]interface{}{
			"status":           "updated",
			"id":               ft.ID,
			"title":            ft.Title,
			"task_status":      ft.Status,
			"completed_at":     ft.CompletedAt,
			"agronomic_log_id": ft.AgronomicLogID,
		})

	default:
		return mcpToolError("Unknown tool: " + name)
	}
}
