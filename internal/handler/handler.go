package handler

import (
	"silo/internal/db"
	"silo/internal/ollama"
)

type Handler struct {
	ollama *ollama.Client
	db     *db.DB
}

func New(oc *ollama.Client, database *db.DB) *Handler {
	return &Handler{ollama: oc, db: database}
}
