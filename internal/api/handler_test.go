package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"scoreboard/internal/game"
	"testing"
)

func TestCreateGame(t *testing.T) {
	store := game.NewStore()
	handler := NewHandler(store)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	body := `{
		"homeTeam": {"name": "Haverhill", "color": "#E63946"},
		"awayTeam": {"name": "Opponent", "color": "#1D74F5"},
		"format": "quarters"
	}`

	req := httptest.NewRequest("POST", "/api/games", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp game.Game
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.ID == "" {
		t.Error("expected game ID in response")
	}
	if resp.HomeTeam.Name != "Haverhill" {
		t.Errorf("expected Haverhill, got %s", resp.HomeTeam.Name)
	}
	if resp.Status != game.StatusActive {
		t.Errorf("expected active status, got %s", resp.Status)
	}
}
