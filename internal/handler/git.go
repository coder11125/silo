package handler

import (
	"encoding/json"
	"net/http"

	"silo/internal/git"
	"silo/internal/ollama"
)

type gitLoadRequest struct {
	Path string `json:"path"`
}

func (h *Handler) GitInfo(w http.ResponseWriter, r *http.Request) {
	var req gitLoadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	info, err := git.Info(req.Path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info)
}

func (h *Handler) GitDiff(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path   string `json:"path"`
		Staged bool   `json:"staged"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	files, err := git.Diff(req.Path, req.Staged)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(files)
}

func (h *Handler) GitLog(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
		N    int    `json:"n"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	commits, err := git.Log(req.Path, req.N)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(commits)
}

func (h *Handler) GitFileTree(w http.ResponseWriter, r *http.Request) {
	var req gitLoadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	files, err := git.FileTree(req.Path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(files)
}

func (h *Handler) GitCommitMessage(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path  string `json:"path"`
		Model string `json:"model"`
		Style string `json:"style"` // conventional, short, detailed
		Diff  string `json:"diff,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	if req.Diff == "" {
		diffs, err := git.Diff(req.Path, true)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		for _, d := range diffs {
			req.Diff += d.Content
		}
	}

	if req.Diff == "" {
		http.Error(w, "no diff found to generate commit message", http.StatusBadRequest)
		return
	}

	if req.Model == "" {
		http.Error(w, "model is required", http.StatusBadRequest)
		return
	}

	styleHint := "Write a concise git commit message."
	switch req.Style {
	case "conventional":
		styleHint = "Write a conventional commit message (e.g., feat:, fix:, chore:)."
	case "short":
		styleHint = "Write a very short commit message (under 50 chars)."
	case "detailed":
		styleHint = "Write a detailed commit message with bullet points."
	}

	systemPrompt := "You are a git commit message generator. " + styleHint + " Respond with ONLY the commit message, no explanation."

	msg, err := h.ollama.ChatSync(req.Model, []ollama.Message{
		{Role: "system", Content: systemPrompt},
		{Role: "user", Content: "Generate a commit message for this diff:\n\n" + req.Diff},
	}, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": msg})
}
