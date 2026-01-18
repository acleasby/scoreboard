package main

import (
	"fmt"
	"log"
	"net/http"
	"scoreboard/internal/api"
	"scoreboard/internal/game"
)

func main() {
	store := game.NewStore()
	handler := api.NewHandler(store)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	port := ":8080"
	fmt.Printf("Scoreboard server starting on http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, mux))
}
