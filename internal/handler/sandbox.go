package handler

import (
	"encoding/json"
	"net/http"

	"silo/internal/sandbox"
)

func (h *Handler) ExecuteCode(w http.ResponseWriter, r *http.Request) {
	var req sandbox.Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	if req.Code == "" {
		http.Error(w, "code is required", http.StatusBadRequest)
		return
	}

	result := sandbox.Execute(req)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *Handler) ListLanguages(w http.ResponseWriter, r *http.Request) {
	langs := sandbox.SupportedLanguages()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(langs)
}
