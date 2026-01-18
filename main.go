package main

import (
	"fmt"
	"log"
	"net/http"
	"scoreboard/internal/api"
	"scoreboard/internal/game"
	"scoreboard/internal/sse"
)

func main() {
	store := game.NewStore()
	broker := sse.NewBroker()
	go broker.Run()

	handler := api.NewHandler(store, broker)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	port := ":8080"
	fmt.Printf("Scoreboard server starting on http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, mux))
}
