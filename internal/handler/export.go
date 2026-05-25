package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"silo/internal/db"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) ExportConversation(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	format := r.URL.Query().Get("format")
	if format == "" {
		format = "markdown"
	}

	var conv db.Conversation
	row := h.db.QueryRow("SELECT id, workspace_id, title, model, system_prompt, created_at, updated_at FROM conversations WHERE id = ?", id)
	if err := row.Scan(&conv.ID, &conv.WorkspaceID, &conv.Title, &conv.Model, &conv.SystemPrompt, &conv.CreatedAt, &conv.UpdatedAt); err != nil {
		http.Error(w, "conversation not found", http.StatusNotFound)
		return
	}

	rows, err := h.db.Query("SELECT role, content, created_at FROM messages WHERE conversation_id = ? ORDER BY created_at ASC", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type exportMsg struct {
		Role      string `json:"role"`
		Content   string `json:"content"`
		CreatedAt string `json:"created_at"`
	}
	var msgs []exportMsg
	for rows.Next() {
		var m exportMsg
		if err := rows.Scan(&m.Role, &m.Content, &m.CreatedAt); err != nil {
			continue
		}
		msgs = append(msgs, m)
	}

	switch format {
	case "json":
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.json"`, conv.Title))
		json.NewEncoder(w).Encode(map[string]interface{}{
			"title":   conv.Title,
			"model":   conv.Model,
			"created": conv.CreatedAt,
			"messages": msgs,
		})

	case "markdown", "md":
		w.Header().Set("Content-Type", "text/markdown")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.md"`, conv.Title))
		fmt.Fprintf(w, "# %s\n\n", conv.Title)
		fmt.Fprintf(w, "Model: %s  \n", conv.Model)
		created, _ := time.Parse("2006-01-02 15:04:05", conv.CreatedAt)
		fmt.Fprintf(w, "Date: %s  \n\n", created.Format("January 2, 2006 at 3:04 PM"))
		fmt.Fprintf(w, "---\n\n")
		for _, m := range msgs {
			roleLabel := "**You**"
			if m.Role == "assistant" {
				roleLabel = "**Assistant**"
			} else if m.Role == "system" {
				roleLabel = "**System**"
			}
			fmt.Fprintf(w, "%s:\n\n%s\n\n", roleLabel, m.Content)
		}

	case "text", "txt":
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.txt"`, conv.Title))
		fmt.Fprintf(w, "%s\n%s\n\n", conv.Title, conv.Model)
		for _, m := range msgs {
			fmt.Fprintf(w, "[%s]\n%s\n\n", m.Role, m.Content)
		}

	default:
		http.Error(w, "unsupported format", http.StatusBadRequest)
	}
}
