package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"scoreboard/internal/game"
	"scoreboard/internal/sse"
	"testing"
)

func TestCreateGame(t *testing.T) {
	store := game.NewStore()
	broker := sse.NewBroker()
	go broker.Run()
	handler := NewHandler(store, broker)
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

func TestGetGame(t *testing.T) {
	store := game.NewStore()
	broker := sse.NewBroker()
	go broker.Run()
	handler := NewHandler(store, broker)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// Create a game first
	home := game.Team{Name: "Home", Color: "#F00", Score: 0}
	away := game.Team{Name: "Away", Color: "#00F", Score: 0}
	created := store.Create(home, away, game.FormatHalves)

	req := httptest.NewRequest("GET", "/api/games/"+created.ID, nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var resp game.Game
	json.NewDecoder(rec.Body).Decode(&resp)

	if resp.ID != created.ID {
		t.Errorf("expected ID %s, got %s", created.ID, resp.ID)
	}
}

func TestGetGameNotFound(t *testing.T) {
	store := game.NewStore()
	broker := sse.NewBroker()
	go broker.Run()
	handler := NewHandler(store, broker)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	req := httptest.NewRequest("GET", "/api/games/notfound", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

func TestUpdateGame(t *testing.T) {
	store := game.NewStore()
	broker := sse.NewBroker()
	go broker.Run()
	handler := NewHandler(store, broker)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	home := game.Team{Name: "Home", Color: "#F00", Score: 0}
	away := game.Team{Name: "Away", Color: "#00F", Score: 0}
	created := store.Create(home, away, game.FormatHalves)

	body := `{"homeTeam": {"name": "New Home", "color": "#0F0", "score": 0}, "currentPeriod": 2}`
	req := httptest.NewRequest("PATCH", "/api/games/"+created.ID, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp game.Game
	json.NewDecoder(rec.Body).Decode(&resp)

	if resp.HomeTeam.Name != "New Home" {
		t.Errorf("expected New Home, got %s", resp.HomeTeam.Name)
	}
	if resp.CurrentPeriod != 2 {
		t.Errorf("expected period 2, got %d", resp.CurrentPeriod)
	}
}

func TestFinalizeGame(t *testing.T) {
	store := game.NewStore()
	broker := sse.NewBroker()
	go broker.Run()
	handler := NewHandler(store, broker)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	home := game.Team{Name: "Home", Color: "#F00", Score: 0}
	away := game.Team{Name: "Away", Color: "#00F", Score: 0}
	created := store.Create(home, away, game.FormatHalves)

	body := `{"status": "final"}`
	req := httptest.NewRequest("PATCH", "/api/games/"+created.ID, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var resp game.Game
	json.NewDecoder(rec.Body).Decode(&resp)

	if resp.Status != game.StatusFinal {
		t.Errorf("expected final status, got %s", resp.Status)
	}
}

func TestUpdateScore(t *testing.T) {
	store := game.NewStore()
	broker := sse.NewBroker()
	go broker.Run()
	handler := NewHandler(store, broker)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	home := game.Team{Name: "Home", Color: "#F00", Score: 0}
	away := game.Team{Name: "Away", Color: "#00F", Score: 0}
	created := store.Create(home, away, game.FormatHalves)

	// Increment home score
	body := `{"team": "home", "delta": 1}`
	req := httptest.NewRequest("POST", "/api/games/"+created.ID+"/score", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp game.Game
	json.NewDecoder(rec.Body).Decode(&resp)

	if resp.HomeTeam.Score != 1 {
		t.Errorf("expected home score 1, got %d", resp.HomeTeam.Score)
	}
}

func TestUpdateScoreCannotGoBelowZero(t *testing.T) {
	store := game.NewStore()
	broker := sse.NewBroker()
	go broker.Run()
	handler := NewHandler(store, broker)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	home := game.Team{Name: "Home", Color: "#F00", Score: 0}
	away := game.Team{Name: "Away", Color: "#00F", Score: 0}
	created := store.Create(home, away, game.FormatHalves)

	body := `{"team": "home", "delta": -1}`
	req := httptest.NewRequest("POST", "/api/games/"+created.ID+"/score", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	var resp game.Game
	json.NewDecoder(rec.Body).Decode(&resp)

	if resp.HomeTeam.Score != 0 {
		t.Errorf("expected score to stay 0, got %d", resp.HomeTeam.Score)
	}
}

func TestUpdateScoreFinalizedGame(t *testing.T) {
	store := game.NewStore()
	broker := sse.NewBroker()
	go broker.Run()
	handler := NewHandler(store, broker)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	home := game.Team{Name: "Home", Color: "#F00", Score: 0}
	away := game.Team{Name: "Away", Color: "#00F", Score: 0}
	created := store.Create(home, away, game.FormatHalves)

	// Finalize game
	created.Status = game.StatusFinal
	store.Update(created)

	body := `{"team": "home", "delta": 1}`
	req := httptest.NewRequest("POST", "/api/games/"+created.ID+"/score", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestListGames(t *testing.T) {
	store := game.NewStore()
	broker := sse.NewBroker()
	go broker.Run()
	handler := NewHandler(store, broker)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	home := game.Team{Name: "Home", Color: "#F00", Score: 0}
	away := game.Team{Name: "Away", Color: "#00F", Score: 0}
	store.Create(home, away, game.FormatHalves)
	store.Create(home, away, game.FormatQuarters)

	req := httptest.NewRequest("GET", "/api/games", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp []game.Game
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(resp) != 2 {
		t.Errorf("expected 2 games, got %d", len(resp))
	}
}

func TestUpdateScoreAbsolute(t *testing.T) {
	store := game.NewStore()
	broker := sse.NewBroker()
	go broker.Run()
	handler := NewHandler(store, broker)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	home := game.Team{Name: "Home", Color: "#F00", Score: 0}
	away := game.Team{Name: "Away", Color: "#00F", Score: 0}
	created := store.Create(home, away, game.FormatHalves)

	score := 7
	body, _ := json.Marshal(map[string]interface{}{"team": "home", "score": score})
	req := httptest.NewRequest("POST", "/api/games/"+created.ID+"/score", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp game.Game
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp.HomeTeam.Score != 7 {
		t.Errorf("expected home score 7, got %d", resp.HomeTeam.Score)
	}
}

func TestUpdateScoreAbsoluteNegativeRejected(t *testing.T) {
	store := game.NewStore()
	broker := sse.NewBroker()
	go broker.Run()
	handler := NewHandler(store, broker)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	home := game.Team{Name: "Home", Color: "#F00", Score: 5}
	away := game.Team{Name: "Away", Color: "#00F", Score: 0}
	created := store.Create(home, away, game.FormatHalves)

	score := -1
	body, _ := json.Marshal(map[string]interface{}{"team": "home", "score": score})
	req := httptest.NewRequest("POST", "/api/games/"+created.ID+"/score", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}

	// Verify the score was not mutated
	req = httptest.NewRequest("GET", "/api/games/"+created.ID, nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	var resp game.Game
	json.NewDecoder(rec.Body).Decode(&resp)

	if resp.HomeTeam.Score != 5 {
		t.Errorf("expected score to stay 5, got %d", resp.HomeTeam.Score)
	}
}

func TestListGamesEmpty(t *testing.T) {
	store := game.NewStore()
	broker := sse.NewBroker()
	go broker.Run()
	handler := NewHandler(store, broker)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	req := httptest.NewRequest("GET", "/api/games", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var resp []game.Game
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(resp) != 0 {
		t.Errorf("expected empty list, got %d", len(resp))
	}
}
