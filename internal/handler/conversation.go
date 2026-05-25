package handler

import (
	"encoding/json"
	"net/http"

	"silo/internal/db"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (h *Handler) ListConversations(w http.ResponseWriter, r *http.Request) {
	wsID := chi.URLParam(r, "id")
	rows, err := h.db.Query(
		"SELECT id, workspace_id, title, model, system_prompt, created_at, updated_at FROM conversations WHERE workspace_id = ? ORDER BY updated_at DESC",
		wsID,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var convs []db.Conversation
	for rows.Next() {
		var c db.Conversation
		if err := rows.Scan(&c.ID, &c.WorkspaceID, &c.Title, &c.Model, &c.SystemPrompt, &c.CreatedAt, &c.UpdatedAt); err != nil {
			continue
		}
		convs = append(convs, c)
	}
	if convs == nil {
		convs = []db.Conversation{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(convs)
}

func (h *Handler) CreateConversation(w http.ResponseWriter, r *http.Request) {
	wsID := chi.URLParam(r, "id")
	var c db.Conversation
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	c.ID = uuid.New().String()
	c.WorkspaceID = wsID

	_, err := h.db.Exec(
		"INSERT INTO conversations (id, workspace_id, title, model, system_prompt) VALUES (?, ?, ?, ?, ?)",
		c.ID, c.WorkspaceID, c.Title, c.Model, c.SystemPrompt,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	row := h.db.QueryRow("SELECT id, workspace_id, title, model, system_prompt, created_at, updated_at FROM conversations WHERE id = ?", c.ID)
	if err := row.Scan(&c.ID, &c.WorkspaceID, &c.Title, &c.Model, &c.SystemPrompt, &c.CreatedAt, &c.UpdatedAt); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(c)
}

func (h *Handler) GetConversation(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var c db.Conversation
	row := h.db.QueryRow("SELECT id, workspace_id, title, model, system_prompt, created_at, updated_at FROM conversations WHERE id = ?", id)
	if err := row.Scan(&c.ID, &c.WorkspaceID, &c.Title, &c.Model, &c.SystemPrompt, &c.CreatedAt, &c.UpdatedAt); err != nil {
		http.Error(w, "conversation not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

func (h *Handler) UpdateConversation(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var c db.Conversation
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	_, err := h.db.Exec(
		"UPDATE conversations SET title = ?, model = ?, system_prompt = ?, updated_at = datetime('now') WHERE id = ?",
		c.Title, c.Model, c.SystemPrompt, id,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	row := h.db.QueryRow("SELECT id, workspace_id, title, model, system_prompt, created_at, updated_at FROM conversations WHERE id = ?", id)
	if err := row.Scan(&c.ID, &c.WorkspaceID, &c.Title, &c.Model, &c.SystemPrompt, &c.CreatedAt, &c.UpdatedAt); err != nil {
		http.Error(w, "conversation not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}

func (h *Handler) DeleteConversation(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	_, err := h.db.Exec("DELETE FROM conversations WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
