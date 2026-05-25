package handler

import (
	"encoding/json"
	"net/http"

	"silo/internal/db"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (h *Handler) ListPrompts(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.Query("SELECT id, name, content, COALESCE(variables,'[]'), COALESCE(tags,'[]'), COALESCE(category,''), created_at, updated_at FROM prompts ORDER BY updated_at DESC")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var prompts []db.Prompt
	for rows.Next() {
		var p db.Prompt
		if err := rows.Scan(&p.ID, &p.Name, &p.Content, &p.Variables, &p.Tags, &p.Category, &p.CreatedAt, &p.UpdatedAt); err != nil {
			continue
		}
		prompts = append(prompts, p)
	}
	if prompts == nil {
		prompts = []db.Prompt{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(prompts)
}

func (h *Handler) CreatePrompt(w http.ResponseWriter, r *http.Request) {
	var p db.Prompt
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	p.ID = uuid.New().String()
	if p.Variables == "" {
		p.Variables = "[]"
	}
	if p.Tags == "" {
		p.Tags = "[]"
	}

	_, err := h.db.Exec(
		"INSERT INTO prompts (id, name, content, variables, tags, category) VALUES (?, ?, ?, ?, ?, ?)",
		p.ID, p.Name, p.Content, p.Variables, p.Tags, p.Category,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	row := h.db.QueryRow("SELECT id, name, content, variables, tags, category, created_at, updated_at FROM prompts WHERE id = ?", p.ID)
	if err := row.Scan(&p.ID, &p.Name, &p.Content, &p.Variables, &p.Tags, &p.Category, &p.CreatedAt, &p.UpdatedAt); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(p)
}

func (h *Handler) GetPrompt(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var p db.Prompt
	row := h.db.QueryRow("SELECT id, name, content, variables, tags, category, created_at, updated_at FROM prompts WHERE id = ?", id)
	if err := row.Scan(&p.ID, &p.Name, &p.Content, &p.Variables, &p.Tags, &p.Category, &p.CreatedAt, &p.UpdatedAt); err != nil {
		http.Error(w, "prompt not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func (h *Handler) UpdatePrompt(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var p db.Prompt
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	_, err := h.db.Exec(
		"UPDATE prompts SET name = ?, content = ?, variables = ?, tags = ?, category = ?, updated_at = datetime('now') WHERE id = ?",
		p.Name, p.Content, p.Variables, p.Tags, p.Category, id,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	row := h.db.QueryRow("SELECT id, name, content, variables, tags, category, created_at, updated_at FROM prompts WHERE id = ?", id)
	if err := row.Scan(&p.ID, &p.Name, &p.Content, &p.Variables, &p.Tags, &p.Category, &p.CreatedAt, &p.UpdatedAt); err != nil {
		http.Error(w, "prompt not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func (h *Handler) DeletePrompt(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	_, err := h.db.Exec("DELETE FROM prompts WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
