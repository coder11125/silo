package main

import (
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"

	"silo"
	"silo/internal/db"
	"silo/internal/server"
)

func main() {
	port := flag.Int("port", 8080, "HTTP port")
	ollamaURL := flag.String("ollama-url", "http://localhost:11434", "Ollama API URL")
	dbPath := flag.String("db", "silo.db", "SQLite database path")
	dev := flag.Bool("dev", false, "Use Vite dev server on :5173")
	flag.Parse()

	if v := os.Getenv("OLLAMA_URL"); v != "" {
		*ollamaURL = v
	}

	database, err := db.Open(*dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer database.Close()

	uiFS := resolveUI()
	srv := server.New(*ollamaURL, database, uiFS, *dev)
	addr := fmt.Sprintf(":%d", *port)
	log.Printf("Silo running at http://localhost%s", addr)
	if err := srv.Listen(addr); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}

func resolveUI() fs.FS {
	distPath := filepath.Join("ui", "dist")
	info, err := os.Stat(filepath.Join(distPath, "index.html"))
	if err == nil && !info.IsDir() {
		return os.DirFS(distPath)
	}

	embedded, err := fs.Sub(silo.UI, "ui/dist")
	if err == nil {
		if _, err := embedded.Open("index.html"); err == nil {
			return embedded
		}
	}

	log.Println("Frontend not found — building now...")
	cmd := exec.Command("npm", "run", "build")
	cmd.Dir = "ui"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("Frontend build failed: %v", err)
	}
	return os.DirFS(distPath)
}
