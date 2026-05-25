package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"silo/internal/rag"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (h *Handler) UploadDocument(w http.ResponseWriter, r *http.Request) {
	r.ParseMultipartForm(10 << 20)
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "no file provided", http.StatusBadRequest)
		return
	}
	defer file.Close()

	wsID := r.FormValue("workspace_id")
	if wsID == "" {
		wsID = "default"
	}

	tmpFile, err := os.CreateTemp("", "silo-upload-*"+filepath.Ext(header.Filename))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer os.Remove(tmpFile.Name())

	if _, err := io.Copy(tmpFile, file); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpFile.Close()

	content, err := extractText(tmpFile.Name(), header.Filename)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to extract text: %v", err), http.StatusBadRequest)
		return
	}

	content = strings.TrimSpace(content)
	if content == "" {
		http.Error(w, "no text content found in file", http.StatusBadRequest)
		return
	}

	id := uuid.New().String()
	_, err = h.db.Exec(
		"INSERT INTO documents (id, workspace_id, name, content, file_type, size, embedding_status) VALUES (?, ?, ?, ?, ?, ?, 'pending')",
		id, wsID, header.Filename, content, header.Header.Get("Content-Type"), header.Size,
	)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Generate embeddings
	go func() {
		embedder := rag.NewEmbedder(h.ollama, "")
		chunks := rag.ChunkText(content, 1000)
		var allBytes []byte
		for _, chunk := range chunks {
			emb, err := embedder.Generate(chunk)
			if err != nil {
				return
			}
			allBytes = append(allBytes, rag.FloatsToBytes(emb)...)
		}
		h.db.Exec("UPDATE documents SET embedding = ?, embedding_status = 'indexed' WHERE id = ?", allBytes, id)
	}()

	row := h.db.QueryRow("SELECT id, workspace_id, name, content, file_type, size, embedding_status, created_at FROM documents WHERE id = ?", id)
	var doc struct {
		ID              string `json:"id"`
		WorkspaceID     string `json:"workspace_id"`
		Name            string `json:"name"`
		Content         string `json:"content"`
		FileType        string `json:"file_type"`
		Size            int64  `json:"size"`
		EmbeddingStatus string `json:"embedding_status"`
		CreatedAt       string `json:"created_at"`
	}
	if err := row.Scan(&doc.ID, &doc.WorkspaceID, &doc.Name, &doc.Content, &doc.FileType, &doc.Size, &doc.EmbeddingStatus, &doc.CreatedAt); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(doc)
}

func (h *Handler) ListDocuments(w http.ResponseWriter, r *http.Request) {
	wsID := r.URL.Query().Get("workspace_id")
	query := "SELECT id, workspace_id, name, file_type, size, embedding_status, created_at FROM documents"
	var args []interface{}
	if wsID != "" {
		query += " WHERE workspace_id = ?"
		args = append(args, wsID)
	}
	query += " ORDER BY created_at DESC"

	rows, err := h.db.Query(query, args...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type docSummary struct {
		ID              string `json:"id"`
		WorkspaceID     string `json:"workspace_id"`
		Name            string `json:"name"`
		FileType        string `json:"file_type"`
		Size            int64  `json:"size"`
		EmbeddingStatus string `json:"embedding_status"`
		CreatedAt       string `json:"created_at"`
	}

	var docs []docSummary
	for rows.Next() {
		var d docSummary
		if err := rows.Scan(&d.ID, &d.WorkspaceID, &d.Name, &d.FileType, &d.Size, &d.EmbeddingStatus, &d.CreatedAt); err != nil {
			continue
		}
		docs = append(docs, d)
	}
	if docs == nil {
		docs = []docSummary{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(docs)
}

func (h *Handler) DeleteDocument(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	_, err := h.db.Exec("DELETE FROM documents WHERE id = ?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) SearchDocuments(w http.ResponseWriter, r *http.Request) {
	var req struct {
		WorkspaceID string `json:"workspace_id"`
		Query       string `json:"query"`
		Model       string `json:"model"`
		TopK        int    `json:"top_k"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	if req.TopK <= 0 {
		req.TopK = 5
	}

	rows, err := h.db.Query("SELECT id, name, content, embedding FROM documents WHERE workspace_id = ? AND embedding IS NOT NULL ORDER BY created_at DESC", req.WorkspaceID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	embedder := rag.NewEmbedder(h.ollama, req.Model)
	queryEmb, err := embedder.Generate(req.Query)
	if err != nil {
		http.Error(w, fmt.Sprintf("failed to generate query embedding: %v", err), http.StatusInternalServerError)
		return
	}

	var allChunks [][]float32
	var allContents []string
	var allDocIDs []string

	for rows.Next() {
		var id, name, content string
		var embedding []byte
		if err := rows.Scan(&id, &name, &content, &embedding); err != nil {
			continue
		}

		chunks := rag.ChunkText(content, 1000)
		embFloats := rag.BytesToFloats(embedding)
		embPerChunk := len(chunks)
		embSize := len(embFloats) / embPerChunk

		for i := 0; i < embPerChunk; i++ {
			start := i * embSize
			end := start + embSize
			if end > len(embFloats) {
				break
			}
			allChunks = append(allChunks, embFloats[start:end])
			allContents = append(allContents, chunks[i])
			allDocIDs = append(allDocIDs, id)
		}
	}

	results := embedder.Search(queryEmb, allChunks, allContents, allDocIDs, req.TopK)
	if results == nil {
		results = []rag.SearchResult{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

func extractText(filePath, filename string) (string, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".txt", ".md", ".csv", ".json", ".xml", ".yaml", ".yml", ".toml", ".ini", ".cfg":
		data, err := os.ReadFile(filePath)
		if err != nil {
			return "", err
		}
		return string(data), nil
	case ".pdf":
		return extractPDF(filePath)
	default:
		data, err := os.ReadFile(filePath)
		if err != nil {
			return "", err
		}
		return string(data), nil
	}
}

func extractPDF(path string) (string, error) {
	cmd := exec.Command("pdftotext", path, "-")
	out, err := cmd.Output()
	if err != nil {
		data, _ := os.ReadFile(path)
		return string(data), nil
	}
	return string(out), nil
}
