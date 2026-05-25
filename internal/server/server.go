package server

import (
	"io/fs"
	"log"
	"net/http"
	"strings"

	"silo/internal/db"
	"silo/internal/handler"
	"silo/internal/ollama"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/rs/cors"
)

type Server struct {
	ollama  *ollama.Client
	router  *chi.Mux
	db      *db.DB
	uiFS    fs.FS
	devMode bool
}

func New(ollamaURL string, database *db.DB, uifs fs.FS, devMode bool) *Server {
	s := &Server{
		ollama:  ollama.New(ollamaURL),
		router:  chi.NewRouter(),
		db:      database,
		uiFS:    uifs,
		devMode: devMode,
	}

	s.setupMiddleware()
	s.setupRoutes()

	return s
}

func (s *Server) setupMiddleware() {
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://localhost:8080"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		AllowCredentials: true,
	})
	s.router.Use(c.Handler)
	s.router.Use(chimw.Logger)
	s.router.Use(chimw.Recoverer)
}

func (s *Server) setupRoutes() {
	h := handler.New(s.ollama, s.db)

	s.router.Route("/api", func(r chi.Router) {
		r.Get("/health", h.Health)
		r.Get("/models", h.ListModels)
		r.Post("/chat/stream", h.ChatStream)

		// Workspaces
		r.Get("/workspaces", h.ListWorkspaces)
		r.Post("/workspaces", h.CreateWorkspace)
		r.Get("/workspaces/{id}", h.GetWorkspace)
		r.Put("/workspaces/{id}", h.UpdateWorkspace)
		r.Delete("/workspaces/{id}", h.DeleteWorkspace)

		// Conversations
		r.Get("/workspaces/{id}/conversations", h.ListConversations)
		r.Post("/workspaces/{id}/conversations", h.CreateConversation)
		r.Get("/conversations/{id}", h.GetConversation)
		r.Put("/conversations/{id}", h.UpdateConversation)
		r.Delete("/conversations/{id}", h.DeleteConversation)

		// Messages
		r.Get("/conversations/{id}/messages", h.ListMessages)
		r.Post("/conversations/{id}/messages", h.CreateMessage)
		r.Put("/messages/{id}", h.UpdateMessage)
		r.Delete("/messages/{id}", h.DeleteMessage)
		r.Get("/conversations/{id}/tree", h.GetMessageTree)

		// Prompts
		r.Get("/prompts", h.ListPrompts)
		r.Post("/prompts", h.CreatePrompt)
		r.Get("/prompts/{id}", h.GetPrompt)
		r.Put("/prompts/{id}", h.UpdatePrompt)
		r.Delete("/prompts/{id}", h.DeletePrompt)

		// Sandbox
		r.Post("/sandbox/execute", h.ExecuteCode)
		r.Get("/sandbox/languages", h.ListLanguages)

		// Git
		r.Post("/git/info", h.GitInfo)
		r.Post("/git/diff", h.GitDiff)
		r.Post("/git/log", h.GitLog)
		r.Post("/git/tree", h.GitFileTree)
		r.Post("/git/commit-message", h.GitCommitMessage)

		// Export
		r.Get("/conversations/{id}/export", h.ExportConversation)

		// RAG
		r.Post("/documents/upload", h.UploadDocument)
		r.Get("/documents", h.ListDocuments)
		r.Delete("/documents/{id}", h.DeleteDocument)
		r.Post("/documents/search", h.SearchDocuments)

		// MCP
		r.Get("/mcp/servers", h.ListMCPServers)
		r.Post("/mcp/servers", h.CreateMCPServer)
		r.Delete("/mcp/servers/{id}", h.DeleteMCPServer)
		r.Get("/mcp/servers/{id}/tools", h.MCPListTools)
		r.Post("/mcp/servers/{id}/call", h.MCPCallTool)

		// Model Comparison
		r.Post("/chat/compare", h.CompareModels)

		// Settings
		r.Get("/settings", h.GetSettings)
		r.Put("/settings", h.UpdateSettings)
	})

	if !s.devMode {
		s.serveStatic()
	} else {
		log.Println("Dev mode: API on :8080, frontend on :5173")
	}
}

func (s *Server) serveStatic() {
	fileServer := http.FileServer(http.FS(s.uiFS))

	s.router.Get("/*", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}

		f, err := s.uiFS.Open(path)
		if err != nil {
			r.URL.Path = "/"
			fileServer.ServeHTTP(w, r)
			return
		}
		f.Close()

		fileServer.ServeHTTP(w, r)
	})
}

func (s *Server) Listen(addr string) error {
	return http.ListenAndServe(addr, s.router)
}
