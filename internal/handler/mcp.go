package handler

import (
	"encoding/json"
	"net/http"

	"silo/internal/mcp"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (h *Handler) ListMCPServers(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query("SELECT id, name, url, api_key, enabled, created_at FROM mcp_servers ORDER BY created_at ASC")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var servers []mcp.ServerInfo
	for rows.Next() {
		var s mcp.ServerInfo
		var enabled int
		if err := rows.Scan(&s.ID, &s.Name, &s.URL, &s.APIKey, &enabled, &s.CreatedAt); err != nil {
			continue
		}
		s.Enabled = enabled == 1
		servers = append(servers, s)
	}
	if servers == nil {
		servers = []mcp.ServerInfo{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(servers)
}

func (h *Handler) CreateMCPServer(w http.ResponseWriter, r *http.Request) {
	var s mcp.ServerInfo
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	s.ID = uuid.New().String()

	enabled := 0
	if s.Enabled {
		enabled = 1
	}

	_, err := h.db.Exec(
		"INSERT INTO mcp_servers (id, name, url, api_key, enabled) VALUES (?, ?, ?, ?, ?)",
		s.ID, s.Name, s.URL, s.APIKey, enabled,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(s)
}

func (h *Handler) DeleteMCPServer(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	_, err := h.db.Exec("DELETE FROM mcp_servers WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) MCPListTools(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var url, apiKey string
	row := h.db.QueryRow("SELECT url, api_key FROM mcp_servers WHERE id = ?", id)
	if err := row.Scan(&url, &apiKey); err != nil {
		http.Error(w, "server not found", http.StatusNotFound)
		return
	}

	client := mcp.NewClient()
	tools, err := client.ListTools(url, apiKey)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if tools == nil {
		tools = []mcp.Tool{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tools)
}

func (h *Handler) MCPCallTool(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		Tool    string                 `json:"tool"`
		Args    map[string]interface{} `json:"args"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	var url, apiKey string
	row := h.db.QueryRow("SELECT url, api_key FROM mcp_servers WHERE id = ?", id)
	if err := row.Scan(&url, &apiKey); err != nil {
		http.Error(w, "server not found", http.StatusNotFound)
		return
	}

	client := mcp.NewClient()
	result, err := client.CallTool(url, apiKey, req.Tool, req.Args)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"result": string(result),
	})
}
