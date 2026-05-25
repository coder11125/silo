package handler

import (
	"encoding/json"
	"net/http"

	"silo/internal/db"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (h *Handler) ListMessages(w http.ResponseWriter, r *http.Request) {
	cid := chi.URLParam(r, "id")
	rows, err := h.db.Query(
		"SELECT id, conversation_id, role, content, COALESCE(parent_id,''), COALESCE(metadata,'{}'), created_at FROM messages WHERE conversation_id = ? ORDER BY created_at ASC",
		cid,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var msgs []db.Message
	for rows.Next() {
		var m db.Message
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.Role, &m.Content, &m.ParentID, &m.Metadata, &m.CreatedAt); err != nil {
			continue
		}
		msgs = append(msgs, m)
	}
	if msgs == nil {
		msgs = []db.Message{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(msgs)
}

func (h *Handler) CreateMessage(w http.ResponseWriter, r *http.Request) {
	cid := chi.URLParam(r, "id")
	var m db.Message
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	m.ID = uuid.New().String()
	m.ConversationID = cid
	if m.Metadata == "" {
		m.Metadata = "{}"
	}

	_, err := h.db.Exec(
		"INSERT INTO messages (id, conversation_id, role, content, parent_id, metadata) VALUES (?, ?, ?, ?, ?, ?)",
		m.ID, m.ConversationID, m.Role, m.Content, m.ParentID, m.Metadata,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	h.db.Exec("UPDATE conversations SET updated_at = datetime('now') WHERE id = ?", cid)

	row := h.db.QueryRow("SELECT id, conversation_id, role, content, COALESCE(parent_id,''), COALESCE(metadata,'{}'), created_at FROM messages WHERE id = ?", m.ID)
	if err := row.Scan(&m.ID, &m.ConversationID, &m.Role, &m.Content, &m.ParentID, &m.Metadata, &m.CreatedAt); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(m)
}

func (h *Handler) UpdateMessage(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var m db.Message
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	_, err := h.db.Exec(
		"UPDATE messages SET content = ?, metadata = ? WHERE id = ?",
		m.Content, m.Metadata, id,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	row := h.db.QueryRow("SELECT id, conversation_id, role, content, COALESCE(parent_id,''), COALESCE(metadata,'{}'), created_at FROM messages WHERE id = ?", id)
	if err := row.Scan(&m.ID, &m.ConversationID, &m.Role, &m.Content, &m.ParentID, &m.Metadata, &m.CreatedAt); err != nil {
		http.Error(w, "message not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m)
}

func (h *Handler) DeleteMessage(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	_, err := h.db.Exec("DELETE FROM messages WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type TreeNode struct {
	Message db.Message `json:"message"`
	Branch  int        `json:"branch"`
}

func (h *Handler) GetMessageTree(w http.ResponseWriter, r *http.Request) {
	cid := chi.URLParam(r, "id")
	rows, err := h.db.Query(
		"SELECT id, conversation_id, role, content, COALESCE(parent_id,''), COALESCE(metadata,'{}'), created_at FROM messages WHERE conversation_id = ? ORDER BY created_at ASC",
		cid,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var msgs []db.Message
	for rows.Next() {
		var m db.Message
		if err := rows.Scan(&m.ID, &m.ConversationID, &m.Role, &m.Content, &m.ParentID, &m.Metadata, &m.CreatedAt); err != nil {
			continue
		}
		msgs = append(msgs, m)
	}

	children := map[string][]db.Message{}
	for _, m := range msgs {
		pid := m.ParentID
		if pid == "" {
			pid = "root"
		}
		children[pid] = append(children[pid], m)
	}

	var buildTree func(parentID string, depth int, branch int) []TreeNode
	buildTree = func(parentID string, depth int, branch int) []TreeNode {
		var nodes []TreeNode
		for i, m := range children[parentID] {
			curBranch := branch
			if i > 0 {
				curBranch = branch + i
			}
			nodes = append(nodes, TreeNode{Message: m, Branch: curBranch})
			nodes = append(nodes, buildTree(m.ID, depth+1, curBranch)...)
		}
		return nodes
	}

	tree := buildTree("root", 0, 0)
	if tree == nil {
		tree = []TreeNode{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tree)
}
