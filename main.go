package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	port := ":8080"
	fmt.Printf("Scoreboard server starting on http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
