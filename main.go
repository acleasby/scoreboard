package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"scoreboard/internal/api"
	"scoreboard/internal/game"
	"scoreboard/internal/sse"
	"strings"
)

//go:embed frontend/dist/*
var frontendFS embed.FS

func main() {
	store := game.NewStore()
	broker := sse.NewBroker()
	go broker.Run()

	handler := api.NewHandler(store, broker)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// Serve static files from embedded frontend
	distFS, err := fs.Sub(frontendFS, "frontend/dist")
	if err != nil {
		log.Fatal("Failed to create sub filesystem:", err)
	}
	fileServer := http.FileServer(http.FS(distFS))

	// Handle all non-API routes with the SPA
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// If requesting a file that exists, serve it
		path := r.URL.Path
		if path == "/" {
			path = "/index.html"
		}

		// Try to open the file
		f, err := distFS.Open(strings.TrimPrefix(path, "/"))
		if err == nil {
			f.Close()
			fileServer.ServeHTTP(w, r)
			return
		}

		// For SPA routing: serve index.html for any non-file route
		if !strings.Contains(path, ".") {
			r.URL.Path = "/"
			fileServer.ServeHTTP(w, r)
			return
		}

		// File not found
		http.NotFound(w, r)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Scoreboard server starting on http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
