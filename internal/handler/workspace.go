package handler

import (
	"encoding/json"
	"net/http"

	"silo/internal/db"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (h *Handler) ListWorkspaces(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query("SELECT id, name, description, system_prompt, default_model, created_at, updated_at FROM workspaces ORDER BY created_at ASC")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var workspaces []db.Workspace
	for rows.Next() {
		var ws db.Workspace
		if err := rows.Scan(&ws.ID, &ws.Name, &ws.Description, &ws.SystemPrompt, &ws.DefaultModel, &ws.CreatedAt, &ws.UpdatedAt); err != nil {
			continue
		}
		workspaces = append(workspaces, ws)
	}
	if workspaces == nil {
		workspaces = []db.Workspace{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(workspaces)
}

func (h *Handler) CreateWorkspace(w http.ResponseWriter, r *http.Request) {
	var ws db.Workspace
	if err := json.NewDecoder(r.Body).Decode(&ws); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	ws.ID = uuid.New().String()

	_, err := h.db.Exec(
		"INSERT INTO workspaces (id, name, description, system_prompt, default_model) VALUES (?, ?, ?, ?, ?)",
		ws.ID, ws.Name, ws.Description, ws.SystemPrompt, ws.DefaultModel,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	row := h.db.QueryRow("SELECT id, name, description, system_prompt, default_model, created_at, updated_at FROM workspaces WHERE id = ?", ws.ID)
	if err := row.Scan(&ws.ID, &ws.Name, &ws.Description, &ws.SystemPrompt, &ws.DefaultModel, &ws.CreatedAt, &ws.UpdatedAt); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(ws)
}

func (h *Handler) GetWorkspace(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var ws db.Workspace
	row := h.db.QueryRow("SELECT id, name, description, system_prompt, default_model, created_at, updated_at FROM workspaces WHERE id = ?", id)
	if err := row.Scan(&ws.ID, &ws.Name, &ws.Description, &ws.SystemPrompt, &ws.DefaultModel, &ws.CreatedAt, &ws.UpdatedAt); err != nil {
		http.Error(w, "workspace not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ws)
}

func (h *Handler) UpdateWorkspace(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var ws db.Workspace
	if err := json.NewDecoder(r.Body).Decode(&ws); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	_, err := h.db.Exec(
		"UPDATE workspaces SET name = ?, description = ?, system_prompt = ?, default_model = ?, updated_at = datetime('now') WHERE id = ?",
		ws.Name, ws.Description, ws.SystemPrompt, ws.DefaultModel, id,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	row := h.db.QueryRow("SELECT id, name, description, system_prompt, default_model, created_at, updated_at FROM workspaces WHERE id = ?", id)
	if err := row.Scan(&ws.ID, &ws.Name, &ws.Description, &ws.SystemPrompt, &ws.DefaultModel, &ws.CreatedAt, &ws.UpdatedAt); err != nil {
		http.Error(w, "workspace not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ws)
}

func (h *Handler) DeleteWorkspace(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	_, err := h.db.Exec("DELETE FROM workspaces WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
