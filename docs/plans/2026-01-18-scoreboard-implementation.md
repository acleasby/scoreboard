# Scoreboard Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a real-time sports scoreboard with Go backend and Vue.js frontend where game owners control scores and observers receive live SSE updates.

**Architecture:** Go HTTP server serves REST API for game CRUD and SSE for real-time updates, plus static files for the Vue SPA. Games stored in-memory with mutex protection. Vue app uses composables for game state and ownership management.

**Tech Stack:** Go 1.25, Vue 3, TypeScript, Vite, Vue Router, Server-Sent Events

---

## Phase 1: Project Setup

### Task 1: Initialize Go Module

**Files:**
- Create: `go.mod`
- Create: `main.go`

**Step 1: Initialize Go module**

Run:
```bash
cd /home/andrew/dev/scoreboard
go mod init scoreboard
```

Expected: Creates `go.mod` with module name

**Step 2: Create minimal main.go**

Create `main.go`:
```go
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
```

**Step 3: Verify it compiles**

Run: `go build -o scoreboard .`
Expected: Creates `scoreboard` binary without errors

**Step 4: Commit**

```bash
git add go.mod main.go
git commit -m "feat: initialize Go module with minimal server"
```

---

### Task 2: Initialize Vue Project

**Files:**
- Create: `frontend/` directory with Vite + Vue + TypeScript scaffold

**Step 1: Create Vue project with Vite**

Run:
```bash
cd /home/andrew/dev/scoreboard
npm create vite@latest frontend -- --template vue-ts
```

Expected: Creates `frontend/` directory with Vue + TypeScript template

**Step 2: Install dependencies**

Run:
```bash
cd /home/andrew/dev/scoreboard/frontend
npm install
```

Expected: Installs all dependencies, creates `node_modules/`

**Step 3: Install Vue Router**

Run:
```bash
cd /home/andrew/dev/scoreboard/frontend
npm install vue-router@4
```

Expected: Adds vue-router to package.json dependencies

**Step 4: Verify dev server works**

Run:
```bash
cd /home/andrew/dev/scoreboard/frontend
npm run dev &
sleep 3
curl -s http://localhost:5173 | head -20
pkill -f "vite"
```

Expected: Returns HTML containing Vite/Vue app

**Step 5: Commit**

```bash
cd /home/andrew/dev/scoreboard
git add frontend/
git commit -m "feat: scaffold Vue + TypeScript frontend with Vite"
```

---

## Phase 2: Backend Data Model

### Task 3: Create Game Types

**Files:**
- Create: `internal/game/types.go`
- Create: `internal/game/types_test.go`

**Step 1: Write test for game types**

Create `internal/game/types_test.go`:
```go
package game

import (
	"testing"
	"time"
)

func TestNewGame(t *testing.T) {
	home := Team{Name: "Haverhill", Color: "#E63946", Score: 0}
	away := Team{Name: "Opponent", Color: "#1D74F5", Score: 0}

	g := NewGame(home, away, FormatQuarters)

	if g.ID == "" {
		t.Error("expected game ID to be set")
	}
	if len(g.ID) != 6 {
		t.Errorf("expected 6-char ID, got %d", len(g.ID))
	}
	if g.HomeTeam.Name != "Haverhill" {
		t.Errorf("expected home team Haverhill, got %s", g.HomeTeam.Name)
	}
	if g.AwayTeam.Name != "Opponent" {
		t.Errorf("expected away team Opponent, got %s", g.AwayTeam.Name)
	}
	if g.Format != FormatQuarters {
		t.Errorf("expected quarters format, got %s", g.Format)
	}
	if g.CurrentPeriod != 1 {
		t.Errorf("expected period 1, got %d", g.CurrentPeriod)
	}
	if g.Status != StatusActive {
		t.Errorf("expected active status, got %s", g.Status)
	}
	if g.CreatedAt.IsZero() {
		t.Error("expected CreatedAt to be set")
	}
}

func TestFormatNoneStartsAtPeriodZero(t *testing.T) {
	home := Team{Name: "A", Color: "#000", Score: 0}
	away := Team{Name: "B", Color: "#FFF", Score: 0}

	g := NewGame(home, away, FormatNone)

	if g.CurrentPeriod != 0 {
		t.Errorf("expected period 0 for FormatNone, got %d", g.CurrentPeriod)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/game/... -v`
Expected: FAIL - package does not exist

**Step 3: Implement game types**

Create `internal/game/types.go`:
```go
package game

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
	"time"
)

type GameFormat string

const (
	FormatHalves   GameFormat = "halves"
	FormatQuarters GameFormat = "quarters"
	FormatPeriods  GameFormat = "periods"
	FormatInnings  GameFormat = "innings"
	FormatSets     GameFormat = "sets"
	FormatNone     GameFormat = "none"
)

type GameStatus string

const (
	StatusActive GameStatus = "active"
	StatusFinal  GameStatus = "final"
)

type Team struct {
	Name  string `json:"name"`
	Color string `json:"color"`
	Score int    `json:"score"`
}

type Game struct {
	ID            string     `json:"id"`
	HomeTeam      Team       `json:"homeTeam"`
	AwayTeam      Team       `json:"awayTeam"`
	Format        GameFormat `json:"format"`
	CurrentPeriod int        `json:"currentPeriod"`
	Status        GameStatus `json:"status"`
	CreatedAt     time.Time  `json:"createdAt"`
}

func NewGame(home, away Team, format GameFormat) *Game {
	period := 1
	if format == FormatNone {
		period = 0
	}
	return &Game{
		ID:            generateID(),
		HomeTeam:      home,
		AwayTeam:      away,
		Format:        format,
		CurrentPeriod: period,
		Status:        StatusActive,
		CreatedAt:     time.Now(),
	}
}

func generateID() string {
	b := make([]byte, 6)
	rand.Read(b)
	// Use URL-safe base64, take first 6 chars
	id := base64.URLEncoding.EncodeToString(b)
	id = strings.ReplaceAll(id, "-", "a")
	id = strings.ReplaceAll(id, "_", "b")
	return id[:6]
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/game/... -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/
git commit -m "feat: add game types and NewGame constructor"
```

---

### Task 4: Create In-Memory Game Store

**Files:**
- Create: `internal/game/store.go`
- Create: `internal/game/store_test.go`

**Step 1: Write tests for store**

Create `internal/game/store_test.go`:
```go
package game

import (
	"testing"
)

func TestStoreCreateAndGet(t *testing.T) {
	store := NewStore()
	home := Team{Name: "Home", Color: "#F00", Score: 0}
	away := Team{Name: "Away", Color: "#00F", Score: 0}

	game := store.Create(home, away, FormatHalves)

	if game.ID == "" {
		t.Fatal("expected game to have ID")
	}

	retrieved, ok := store.Get(game.ID)
	if !ok {
		t.Fatal("expected to find game by ID")
	}
	if retrieved.HomeTeam.Name != "Home" {
		t.Errorf("expected Home, got %s", retrieved.HomeTeam.Name)
	}
}

func TestStoreGetNotFound(t *testing.T) {
	store := NewStore()

	_, ok := store.Get("notfound")
	if ok {
		t.Error("expected not found")
	}
}

func TestStoreUpdate(t *testing.T) {
	store := NewStore()
	home := Team{Name: "Home", Color: "#F00", Score: 0}
	away := Team{Name: "Away", Color: "#00F", Score: 0}
	game := store.Create(home, away, FormatHalves)

	game.HomeTeam.Score = 10
	updated, ok := store.Update(game)

	if !ok {
		t.Fatal("expected update to succeed")
	}
	if updated.HomeTeam.Score != 10 {
		t.Errorf("expected score 10, got %d", updated.HomeTeam.Score)
	}

	retrieved, _ := store.Get(game.ID)
	if retrieved.HomeTeam.Score != 10 {
		t.Errorf("expected persisted score 10, got %d", retrieved.HomeTeam.Score)
	}
}
```

**Step 2: Run tests to verify they fail**

Run: `go test ./internal/game/... -v`
Expected: FAIL - NewStore undefined

**Step 3: Implement store**

Create `internal/game/store.go`:
```go
package game

import (
	"sync"
)

type Store struct {
	mu    sync.RWMutex
	games map[string]*Game
}

func NewStore() *Store {
	return &Store{
		games: make(map[string]*Game),
	}
}

func (s *Store) Create(home, away Team, format GameFormat) *Game {
	game := NewGame(home, away, format)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.games[game.ID] = game
	return game
}

func (s *Store) Get(id string) (*Game, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	game, ok := s.games[id]
	if !ok {
		return nil, false
	}
	// Return a copy to prevent race conditions
	copy := *game
	return &copy, true
}

func (s *Store) Update(game *Game) (*Game, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.games[game.ID]; !ok {
		return nil, false
	}
	s.games[game.ID] = game
	copy := *game
	return &copy, true
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/game/... -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/game/store.go internal/game/store_test.go
git commit -m "feat: add thread-safe in-memory game store"
```

---

## Phase 3: Backend API

### Task 5: Create HTTP Handler Structure

**Files:**
- Create: `internal/api/handler.go`
- Modify: `main.go`

**Step 1: Create handler structure**

Create `internal/api/handler.go`:
```go
package api

import (
	"encoding/json"
	"net/http"
	"scoreboard/internal/game"
)

type Handler struct {
	store *game.Store
}

func NewHandler(store *game.Store) *Handler {
	return &Handler{store: store}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/games", h.createGame)
	mux.HandleFunc("GET /api/games/{id}", h.getGame)
	mux.HandleFunc("PATCH /api/games/{id}", h.updateGame)
	mux.HandleFunc("POST /api/games/{id}/score", h.updateScore)
	mux.HandleFunc("GET /api/games/{id}/events", h.streamEvents)
}

func (h *Handler) createGame(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	w.WriteHeader(http.StatusNotImplemented)
}

func (h *Handler) getGame(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	w.WriteHeader(http.StatusNotImplemented)
}

func (h *Handler) updateGame(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	w.WriteHeader(http.StatusNotImplemented)
}

func (h *Handler) updateScore(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	w.WriteHeader(http.StatusNotImplemented)
}

func (h *Handler) streamEvents(w http.ResponseWriter, r *http.Request) {
	// TODO: implement
	w.WriteHeader(http.StatusNotImplemented)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
```

**Step 2: Update main.go to use handler**

Replace `main.go`:
```go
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
```

**Step 3: Verify it compiles**

Run: `go build -o scoreboard .`
Expected: Compiles without errors

**Step 4: Commit**

```bash
git add internal/api/handler.go main.go
git commit -m "feat: add HTTP handler structure with route registration"
```

---

### Task 6: Implement Create Game Endpoint

**Files:**
- Create: `internal/api/handler_test.go`
- Modify: `internal/api/handler.go`

**Step 1: Write test for create game**

Create `internal/api/handler_test.go`:
```go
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
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/api/... -v`
Expected: FAIL - expected 201, got 501

**Step 3: Implement createGame handler**

Update `internal/api/handler.go`, replace `createGame` method:
```go
type CreateGameRequest struct {
	HomeTeam game.Team  `json:"homeTeam"`
	AwayTeam game.Team  `json:"awayTeam"`
	Format   game.GameFormat `json:"format"`
}

func (h *Handler) createGame(w http.ResponseWriter, r *http.Request) {
	var req CreateGameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Validate team names
	if req.HomeTeam.Name == "" || req.AwayTeam.Name == "" {
		writeError(w, http.StatusBadRequest, "team names are required")
		return
	}

	// Truncate names to 30 chars
	if len(req.HomeTeam.Name) > 30 {
		req.HomeTeam.Name = req.HomeTeam.Name[:30]
	}
	if len(req.AwayTeam.Name) > 30 {
		req.AwayTeam.Name = req.AwayTeam.Name[:30]
	}

	// Initialize scores to 0
	req.HomeTeam.Score = 0
	req.AwayTeam.Score = 0

	g := h.store.Create(req.HomeTeam, req.AwayTeam, req.Format)
	writeJSON(w, http.StatusCreated, g)
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./internal/api/... -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/api/
git commit -m "feat: implement POST /api/games endpoint"
```

---

### Task 7: Implement Get Game Endpoint

**Files:**
- Modify: `internal/api/handler_test.go`
- Modify: `internal/api/handler.go`

**Step 1: Write test for get game**

Add to `internal/api/handler_test.go`:
```go
func TestGetGame(t *testing.T) {
	store := game.NewStore()
	handler := NewHandler(store)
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
	handler := NewHandler(store)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	req := httptest.NewRequest("GET", "/api/games/notfound", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/api/... -v -run TestGetGame`
Expected: FAIL - expected 200, got 501

**Step 3: Implement getGame handler**

Update `internal/api/handler.go`, replace `getGame` method:
```go
func (h *Handler) getGame(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	g, ok := h.store.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}
	writeJSON(w, http.StatusOK, g)
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/api/... -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/api/
git commit -m "feat: implement GET /api/games/:id endpoint"
```

---

### Task 8: Implement Update Game Endpoint

**Files:**
- Modify: `internal/api/handler_test.go`
- Modify: `internal/api/handler.go`

**Step 1: Write test for update game**

Add to `internal/api/handler_test.go`:
```go
func TestUpdateGame(t *testing.T) {
	store := game.NewStore()
	handler := NewHandler(store)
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
	handler := NewHandler(store)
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
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/api/... -v -run TestUpdateGame`
Expected: FAIL - expected 200, got 501

**Step 3: Implement updateGame handler**

Update `internal/api/handler.go`, replace `updateGame` method:
```go
type UpdateGameRequest struct {
	HomeTeam      *game.Team      `json:"homeTeam,omitempty"`
	AwayTeam      *game.Team      `json:"awayTeam,omitempty"`
	CurrentPeriod *int            `json:"currentPeriod,omitempty"`
	Status        *game.GameStatus `json:"status,omitempty"`
}

func (h *Handler) updateGame(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	g, ok := h.store.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}

	var req UpdateGameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Apply updates
	if req.HomeTeam != nil {
		if len(req.HomeTeam.Name) > 30 {
			req.HomeTeam.Name = req.HomeTeam.Name[:30]
		}
		g.HomeTeam.Name = req.HomeTeam.Name
		g.HomeTeam.Color = req.HomeTeam.Color
		// Don't update score through this endpoint
	}
	if req.AwayTeam != nil {
		if len(req.AwayTeam.Name) > 30 {
			req.AwayTeam.Name = req.AwayTeam.Name[:30]
		}
		g.AwayTeam.Name = req.AwayTeam.Name
		g.AwayTeam.Color = req.AwayTeam.Color
	}
	if req.CurrentPeriod != nil && *req.CurrentPeriod >= 1 {
		g.CurrentPeriod = *req.CurrentPeriod
	}
	if req.Status != nil {
		g.Status = *req.Status
	}

	updated, _ := h.store.Update(g)
	writeJSON(w, http.StatusOK, updated)
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/api/... -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/api/
git commit -m "feat: implement PATCH /api/games/:id endpoint"
```

---

### Task 9: Implement Score Update Endpoint

**Files:**
- Modify: `internal/api/handler_test.go`
- Modify: `internal/api/handler.go`

**Step 1: Write test for score update**

Add to `internal/api/handler_test.go`:
```go
func TestUpdateScore(t *testing.T) {
	store := game.NewStore()
	handler := NewHandler(store)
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
	handler := NewHandler(store)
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
	handler := NewHandler(store)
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
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/api/... -v -run TestUpdateScore`
Expected: FAIL - expected 200, got 501

**Step 3: Implement updateScore handler**

Update `internal/api/handler.go`, replace `updateScore` method:
```go
type UpdateScoreRequest struct {
	Team  string `json:"team"`  // "home" or "away"
	Delta int    `json:"delta"` // 1 or -1
}

func (h *Handler) updateScore(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	g, ok := h.store.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}

	if g.Status == game.StatusFinal {
		writeError(w, http.StatusBadRequest, "cannot update score of finalized game")
		return
	}

	var req UpdateScoreRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	switch req.Team {
	case "home":
		newScore := g.HomeTeam.Score + req.Delta
		if newScore >= 0 {
			g.HomeTeam.Score = newScore
		}
	case "away":
		newScore := g.AwayTeam.Score + req.Delta
		if newScore >= 0 {
			g.AwayTeam.Score = newScore
		}
	default:
		writeError(w, http.StatusBadRequest, "team must be 'home' or 'away'")
		return
	}

	updated, _ := h.store.Update(g)
	writeJSON(w, http.StatusOK, updated)
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/api/... -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/api/
git commit -m "feat: implement POST /api/games/:id/score endpoint"
```

---

## Phase 4: Server-Sent Events

### Task 10: Add SSE Broadcaster

**Files:**
- Create: `internal/sse/broker.go`
- Create: `internal/sse/broker_test.go`

**Step 1: Write test for SSE broker**

Create `internal/sse/broker_test.go`:
```go
package sse

import (
	"testing"
	"time"
)

func TestBrokerSubscribeAndBroadcast(t *testing.T) {
	broker := NewBroker()
	go broker.Run()

	// Subscribe a client
	ch := broker.Subscribe("game1")
	defer broker.Unsubscribe("game1", ch)

	// Broadcast a message
	broker.Broadcast("game1", []byte(`{"score": 1}`))

	// Should receive the message
	select {
	case msg := <-ch:
		if string(msg) != `{"score": 1}` {
			t.Errorf("unexpected message: %s", msg)
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("timeout waiting for message")
	}
}

func TestBrokerMultipleSubscribers(t *testing.T) {
	broker := NewBroker()
	go broker.Run()

	ch1 := broker.Subscribe("game1")
	ch2 := broker.Subscribe("game1")
	defer broker.Unsubscribe("game1", ch1)
	defer broker.Unsubscribe("game1", ch2)

	broker.Broadcast("game1", []byte(`test`))

	// Both should receive
	for i, ch := range []chan []byte{ch1, ch2} {
		select {
		case <-ch:
			// OK
		case <-time.After(100 * time.Millisecond):
			t.Errorf("client %d timeout", i)
		}
	}
}

func TestBrokerDifferentGames(t *testing.T) {
	broker := NewBroker()
	go broker.Run()

	ch1 := broker.Subscribe("game1")
	ch2 := broker.Subscribe("game2")
	defer broker.Unsubscribe("game1", ch1)
	defer broker.Unsubscribe("game2", ch2)

	broker.Broadcast("game1", []byte(`game1 msg`))

	// game1 subscriber should receive
	select {
	case <-ch1:
		// OK
	case <-time.After(100 * time.Millisecond):
		t.Error("game1 timeout")
	}

	// game2 subscriber should NOT receive
	select {
	case <-ch2:
		t.Error("game2 should not receive game1 message")
	case <-time.After(50 * time.Millisecond):
		// OK - no message
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./internal/sse/... -v`
Expected: FAIL - package does not exist

**Step 3: Implement SSE broker**

Create `internal/sse/broker.go`:
```go
package sse

import (
	"sync"
)

type Broker struct {
	mu          sync.RWMutex
	subscribers map[string]map[chan []byte]struct{}
	broadcast   chan broadcastMsg
	subscribe   chan subscribeMsg
	unsubscribe chan unsubscribeMsg
}

type broadcastMsg struct {
	gameID string
	data   []byte
}

type subscribeMsg struct {
	gameID string
	ch     chan []byte
}

type unsubscribeMsg struct {
	gameID string
	ch     chan []byte
}

func NewBroker() *Broker {
	return &Broker{
		subscribers: make(map[string]map[chan []byte]struct{}),
		broadcast:   make(chan broadcastMsg, 100),
		subscribe:   make(chan subscribeMsg, 100),
		unsubscribe: make(chan unsubscribeMsg, 100),
	}
}

func (b *Broker) Run() {
	for {
		select {
		case msg := <-b.subscribe:
			if b.subscribers[msg.gameID] == nil {
				b.subscribers[msg.gameID] = make(map[chan []byte]struct{})
			}
			b.subscribers[msg.gameID][msg.ch] = struct{}{}

		case msg := <-b.unsubscribe:
			if subs, ok := b.subscribers[msg.gameID]; ok {
				delete(subs, msg.ch)
				close(msg.ch)
				if len(subs) == 0 {
					delete(b.subscribers, msg.gameID)
				}
			}

		case msg := <-b.broadcast:
			if subs, ok := b.subscribers[msg.gameID]; ok {
				for ch := range subs {
					select {
					case ch <- msg.data:
					default:
						// Skip slow clients
					}
				}
			}
		}
	}
}

func (b *Broker) Subscribe(gameID string) chan []byte {
	ch := make(chan []byte, 10)
	b.subscribe <- subscribeMsg{gameID: gameID, ch: ch}
	return ch
}

func (b *Broker) Unsubscribe(gameID string, ch chan []byte) {
	b.unsubscribe <- unsubscribeMsg{gameID: gameID, ch: ch}
}

func (b *Broker) Broadcast(gameID string, data []byte) {
	b.broadcast <- broadcastMsg{gameID: gameID, data: data}
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./internal/sse/... -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/sse/
git commit -m "feat: add SSE broker for game update broadcasting"
```

---

### Task 11: Integrate SSE with Handler

**Files:**
- Modify: `internal/api/handler.go`
- Modify: `main.go`

**Step 1: Update handler to use broker**

Update `internal/api/handler.go`:

Add broker field and update constructor:
```go
import (
	"encoding/json"
	"net/http"
	"scoreboard/internal/game"
	"scoreboard/internal/sse"
	"time"
)

type Handler struct {
	store  *game.Store
	broker *sse.Broker
}

func NewHandler(store *game.Store, broker *sse.Broker) *Handler {
	return &Handler{store: store, broker: broker}
}
```

Add broadcast helper and update mutating methods to broadcast:
```go
func (h *Handler) broadcastUpdate(g *game.Game) {
	data, _ := json.Marshal(g)
	h.broker.Broadcast(g.ID, data)
}
```

Update `createGame` to broadcast (add at end before writeJSON):
```go
	h.broadcastUpdate(g)
```

Update `updateGame` to broadcast (add at end before writeJSON):
```go
	h.broadcastUpdate(updated)
```

Update `updateScore` to broadcast (add at end before writeJSON):
```go
	h.broadcastUpdate(updated)
```

Implement `streamEvents`:
```go
func (h *Handler) streamEvents(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	_, ok := h.store.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}

	// Set SSE headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "SSE not supported", http.StatusInternalServerError)
		return
	}

	// Subscribe to updates
	ch := h.broker.Subscribe(id)
	defer h.broker.Unsubscribe(id, ch)

	// Send initial state
	if g, ok := h.store.Get(id); ok {
		data, _ := json.Marshal(g)
		w.Write([]byte("event: update\n"))
		w.Write([]byte("data: "))
		w.Write(data)
		w.Write([]byte("\n\n"))
		flusher.Flush()
	}

	// Set up ping ticker
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case data := <-ch:
			w.Write([]byte("event: update\n"))
			w.Write([]byte("data: "))
			w.Write(data)
			w.Write([]byte("\n\n"))
			flusher.Flush()
		case <-ticker.C:
			w.Write([]byte("event: ping\n"))
			w.Write([]byte("data: {}\n\n"))
			flusher.Flush()
		}
	}
}
```

**Step 2: Update main.go**

Replace `main.go`:
```go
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
```

**Step 3: Update handler tests for new constructor**

Update test file `internal/api/handler_test.go` - change all `NewHandler(store)` to `NewHandler(store, broker)` and add broker setup:
```go
// At the top of each test function, after creating store:
broker := sse.NewBroker()
go broker.Run()
handler := NewHandler(store, broker)
```

Add import for sse package.

**Step 4: Run tests to verify they pass**

Run: `go test ./... -v`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/api/ main.go
git commit -m "feat: integrate SSE broadcasting with API handler"
```

---

## Phase 5: Frontend Setup

### Task 12: Configure Vue Router

**Files:**
- Modify: `frontend/src/main.ts`
- Create: `frontend/src/router/index.ts`
- Modify: `frontend/src/App.vue`

**Step 1: Create router configuration**

Create `frontend/src/router/index.ts`:
```typescript
import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'home',
      component: () => import('../views/HomeView.vue')
    },
    {
      path: '/game/:id',
      name: 'game',
      component: () => import('../views/GameView.vue')
    },
    {
      path: '/:pathMatch(.*)*',
      name: 'not-found',
      component: () => import('../views/NotFoundView.vue')
    }
  ]
})

export default router
```

**Step 2: Update main.ts to use router**

Replace `frontend/src/main.ts`:
```typescript
import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import './style.css'

createApp(App).use(router).mount('#app')
```

**Step 3: Update App.vue**

Replace `frontend/src/App.vue`:
```vue
<template>
  <RouterView />
</template>

<script setup lang="ts">
</script>

<style>
html, body, #app {
  margin: 0;
  padding: 0;
  height: 100%;
  width: 100%;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
}
</style>
```

**Step 4: Create placeholder views**

Create `frontend/src/views/HomeView.vue`:
```vue
<template>
  <div class="home">
    <h1>Scoreboard</h1>
    <button @click="createGame">Create Game</button>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'

const router = useRouter()

function createGame() {
  // TODO: implement
  router.push('/game/test')
}
</script>

<style scoped>
.home {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100vh;
  gap: 1rem;
}
</style>
```

Create `frontend/src/views/GameView.vue`:
```vue
<template>
  <div class="game">
    <p>Game: {{ route.params.id }}</p>
  </div>
</template>

<script setup lang="ts">
import { useRoute } from 'vue-router'

const route = useRoute()
</script>

<style scoped>
.game {
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
```

Create `frontend/src/views/NotFoundView.vue`:
```vue
<template>
  <div class="not-found">
    <h1>Game Not Found</h1>
    <RouterLink to="/">Create a new game</RouterLink>
  </div>
</template>

<style scoped>
.not-found {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100vh;
  gap: 1rem;
}
</style>
```

**Step 5: Verify dev server works**

Run:
```bash
cd /home/andrew/dev/scoreboard/frontend
npm run dev &
sleep 3
curl -s http://localhost:5173 | grep -o "Scoreboard" | head -1
pkill -f "vite"
```

Expected: Returns "Scoreboard"

**Step 6: Commit**

```bash
git add frontend/src/
git commit -m "feat: configure Vue Router with placeholder views"
```

---

### Task 13: Create API Client and Types

**Files:**
- Create: `frontend/src/types/game.ts`
- Create: `frontend/src/api/client.ts`

**Step 1: Create TypeScript types**

Create `frontend/src/types/game.ts`:
```typescript
export type GameFormat = 'halves' | 'quarters' | 'periods' | 'innings' | 'sets' | 'none'
export type GameStatus = 'active' | 'final'

export interface Team {
  name: string
  color: string
  score: number
}

export interface Game {
  id: string
  homeTeam: Team
  awayTeam: Team
  format: GameFormat
  currentPeriod: number
  status: GameStatus
  createdAt: string
}

export interface CreateGameRequest {
  homeTeam: { name: string; color: string }
  awayTeam: { name: string; color: string }
  format: GameFormat
}

export interface UpdateGameRequest {
  homeTeam?: { name: string; color: string; score: number }
  awayTeam?: { name: string; color: string; score: number }
  currentPeriod?: number
  status?: GameStatus
}

export interface UpdateScoreRequest {
  team: 'home' | 'away'
  delta: 1 | -1
}
```

**Step 2: Create API client**

Create `frontend/src/api/client.ts`:
```typescript
import type { Game, CreateGameRequest, UpdateGameRequest, UpdateScoreRequest } from '../types/game'

const API_BASE = '/api'

async function handleResponse<T>(response: Response): Promise<T> {
  if (!response.ok) {
    const error = await response.json().catch(() => ({ error: 'Unknown error' }))
    throw new Error(error.error || 'Request failed')
  }
  return response.json()
}

export async function createGame(request: CreateGameRequest): Promise<Game> {
  const response = await fetch(`${API_BASE}/games`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(request)
  })
  return handleResponse<Game>(response)
}

export async function getGame(id: string): Promise<Game> {
  const response = await fetch(`${API_BASE}/games/${id}`)
  return handleResponse<Game>(response)
}

export async function updateGame(id: string, request: UpdateGameRequest): Promise<Game> {
  const response = await fetch(`${API_BASE}/games/${id}`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(request)
  })
  return handleResponse<Game>(response)
}

export async function updateScore(id: string, request: UpdateScoreRequest): Promise<Game> {
  const response = await fetch(`${API_BASE}/games/${id}/score`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(request)
  })
  return handleResponse<Game>(response)
}

export function subscribeToGame(id: string, onUpdate: (game: Game) => void): () => void {
  const eventSource = new EventSource(`${API_BASE}/games/${id}/events`)

  eventSource.addEventListener('update', (event) => {
    const game = JSON.parse(event.data) as Game
    onUpdate(game)
  })

  eventSource.addEventListener('error', () => {
    // EventSource will auto-reconnect
    console.warn('SSE connection error, reconnecting...')
  })

  return () => eventSource.close()
}
```

**Step 3: Commit**

```bash
git add frontend/src/types/ frontend/src/api/
git commit -m "feat: add TypeScript types and API client"
```

---

### Task 14: Create Ownership Composable

**Files:**
- Create: `frontend/src/composables/useOwnership.ts`

**Step 1: Create ownership composable**

Create `frontend/src/composables/useOwnership.ts`:
```typescript
import { ref, computed } from 'vue'

const STORAGE_KEY = 'scoreboard_owned_games'

function loadOwnedGames(): string[] {
  try {
    const stored = localStorage.getItem(STORAGE_KEY)
    return stored ? JSON.parse(stored) : []
  } catch {
    return []
  }
}

function saveOwnedGames(games: string[]): void {
  localStorage.setItem(STORAGE_KEY, JSON.stringify(games))
}

const ownedGames = ref<string[]>(loadOwnedGames())

export function useOwnership() {
  function addOwnedGame(gameId: string): void {
    if (!ownedGames.value.includes(gameId)) {
      ownedGames.value = [...ownedGames.value, gameId]
      saveOwnedGames(ownedGames.value)
    }
  }

  function isOwner(gameId: string): boolean {
    return ownedGames.value.includes(gameId)
  }

  const isOwnerComputed = (gameId: string) => computed(() => isOwner(gameId))

  return {
    ownedGames,
    addOwnedGame,
    isOwner,
    isOwnerComputed
  }
}
```

**Step 2: Commit**

```bash
git add frontend/src/composables/
git commit -m "feat: add ownership composable for localStorage management"
```

---

### Task 15: Create Game Composable

**Files:**
- Create: `frontend/src/composables/useGame.ts`

**Step 1: Create game composable**

Create `frontend/src/composables/useGame.ts`:
```typescript
import { ref, onMounted, onUnmounted } from 'vue'
import type { Game } from '../types/game'
import { getGame, subscribeToGame, updateScore as apiUpdateScore, updateGame as apiUpdateGame } from '../api/client'

export function useGame(gameId: string) {
  const game = ref<Game | null>(null)
  const loading = ref(true)
  const error = ref<string | null>(null)
  const connected = ref(false)

  let unsubscribe: (() => void) | null = null

  async function loadGame() {
    try {
      loading.value = true
      error.value = null
      game.value = await getGame(gameId)
      connected.value = true
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to load game'
      connected.value = false
    } finally {
      loading.value = false
    }
  }

  function subscribe() {
    unsubscribe = subscribeToGame(gameId, (updatedGame) => {
      game.value = updatedGame
      connected.value = true
    })
  }

  async function incrementScore(team: 'home' | 'away') {
    if (!game.value || game.value.status === 'final') return
    try {
      game.value = await apiUpdateScore(gameId, { team, delta: 1 })
    } catch (e) {
      console.error('Failed to update score:', e)
    }
  }

  async function decrementScore(team: 'home' | 'away') {
    if (!game.value || game.value.status === 'final') return
    try {
      game.value = await apiUpdateScore(gameId, { team, delta: -1 })
    } catch (e) {
      console.error('Failed to update score:', e)
    }
  }

  async function updateTeam(team: 'home' | 'away', name: string, color: string) {
    if (!game.value) return
    try {
      const update = team === 'home'
        ? { homeTeam: { name, color, score: game.value.homeTeam.score } }
        : { awayTeam: { name, color, score: game.value.awayTeam.score } }
      game.value = await apiUpdateGame(gameId, update)
    } catch (e) {
      console.error('Failed to update team:', e)
    }
  }

  async function advancePeriod() {
    if (!game.value) return
    try {
      game.value = await apiUpdateGame(gameId, {
        currentPeriod: game.value.currentPeriod + 1
      })
    } catch (e) {
      console.error('Failed to advance period:', e)
    }
  }

  async function setPeriod(period: number) {
    if (!game.value || period < 1) return
    try {
      game.value = await apiUpdateGame(gameId, { currentPeriod: period })
    } catch (e) {
      console.error('Failed to set period:', e)
    }
  }

  async function finalizeGame() {
    if (!game.value) return
    try {
      game.value = await apiUpdateGame(gameId, { status: 'final' })
    } catch (e) {
      console.error('Failed to finalize game:', e)
    }
  }

  async function reopenGame() {
    if (!game.value) return
    try {
      game.value = await apiUpdateGame(gameId, { status: 'active' })
    } catch (e) {
      console.error('Failed to reopen game:', e)
    }
  }

  async function refresh() {
    await loadGame()
  }

  onMounted(() => {
    loadGame()
    subscribe()
  })

  onUnmounted(() => {
    if (unsubscribe) {
      unsubscribe()
    }
  })

  return {
    game,
    loading,
    error,
    connected,
    incrementScore,
    decrementScore,
    updateTeam,
    advancePeriod,
    setPeriod,
    finalizeGame,
    reopenGame,
    refresh
  }
}
```

**Step 2: Commit**

```bash
git add frontend/src/composables/useGame.ts
git commit -m "feat: add game composable with SSE subscription"
```

---

## Phase 6: Frontend Components

### Task 16: Create TeamScore Component

**Files:**
- Create: `frontend/src/components/TeamScore.vue`

**Step 1: Create TeamScore component**

Create `frontend/src/components/TeamScore.vue`:
```vue
<template>
  <div class="team-score" :style="{ backgroundColor: team.color }">
    <div class="team-header">
      <span class="team-name">{{ team.name }}</span>
      <button v-if="isOwner && showSettings" class="settings-btn" @click="$emit('openSettings')">
        <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="12" cy="12" r="3"/>
          <path d="M12 1v4M12 19v4M4.22 4.22l2.83 2.83M16.95 16.95l2.83 2.83M1 12h4M19 12h4M4.22 19.78l2.83-2.83M16.95 7.05l2.83-2.83"/>
        </svg>
      </button>
    </div>

    <div class="score-container">
      <button
        v-if="isOwner && !isFinal"
        class="score-btn decrement"
        @click="$emit('decrement')"
      >-</button>

      <span class="score">{{ team.score }}</span>

      <button
        v-if="isOwner && !isFinal"
        class="score-btn increment"
        @click="$emit('increment')"
      >+</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { Team } from '../types/game'

defineProps<{
  team: Team
  isOwner: boolean
  isFinal: boolean
  showSettings?: boolean
}>()

defineEmits<{
  increment: []
  decrement: []
  openSettings: []
}>()
</script>

<style scoped>
.team-score {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  flex: 1;
  padding: 1rem;
  color: white;
  position: relative;
}

.team-header {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin-bottom: 1rem;
}

.team-name {
  font-size: 2rem;
  font-weight: bold;
  text-shadow: 0 2px 4px rgba(0, 0, 0, 0.3);
}

.settings-btn {
  background: rgba(255, 255, 255, 0.2);
  border: none;
  border-radius: 50%;
  padding: 0.5rem;
  cursor: pointer;
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
}

.settings-btn:hover {
  background: rgba(255, 255, 255, 0.3);
}

.score-container {
  display: flex;
  align-items: center;
  gap: 1rem;
}

.score {
  font-size: 8rem;
  font-weight: bold;
  line-height: 1;
  text-shadow: 0 4px 8px rgba(0, 0, 0, 0.3);
  min-width: 3ch;
  text-align: center;
}

.score-btn {
  width: 3rem;
  height: 3rem;
  border-radius: 50%;
  border: 3px solid white;
  background: rgba(255, 255, 255, 0.2);
  color: white;
  font-size: 2rem;
  font-weight: bold;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
}

.score-btn:hover {
  background: rgba(255, 255, 255, 0.4);
}

.score-btn:active {
  transform: scale(0.95);
}
</style>
```

**Step 2: Commit**

```bash
git add frontend/src/components/TeamScore.vue
git commit -m "feat: add TeamScore component with owner controls"
```

---

### Task 17: Create PeriodDisplay Component

**Files:**
- Create: `frontend/src/components/PeriodDisplay.vue`

**Step 1: Create PeriodDisplay component**

Create `frontend/src/components/PeriodDisplay.vue`:
```vue
<template>
  <div class="period-display" v-if="format !== 'none'">
    <span class="period-text">{{ periodText }}</span>
    <span v-if="isFinal" class="final-badge">Final</span>
  </div>
  <div class="period-display" v-else-if="isFinal">
    <span class="final-badge">Final</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { GameFormat } from '../types/game'

const props = defineProps<{
  format: GameFormat
  currentPeriod: number
  isFinal: boolean
}>()

const periodText = computed(() => {
  const p = props.currentPeriod

  switch (props.format) {
    case 'halves':
      if (p === 1) return '1st Half'
      if (p === 2) return '2nd Half'
      return `OT ${p - 2}`

    case 'quarters':
      if (p === 1) return '1st Qtr'
      if (p === 2) return '2nd Qtr'
      if (p === 3) return '3rd Qtr'
      if (p === 4) return '4th Qtr'
      return `OT ${p - 4}`

    case 'periods':
      if (p === 1) return '1st Period'
      if (p === 2) return '2nd Period'
      if (p === 3) return '3rd Period'
      return `OT ${p - 3}`

    case 'innings':
      const suffix = p === 1 ? 'st' : p === 2 ? 'nd' : p === 3 ? 'rd' : 'th'
      return `${p}${suffix} Inning`

    case 'sets':
      return `Set ${p}`

    default:
      return ''
  }
})
</script>

<style scoped>
.period-display {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.5rem 1rem;
  background: rgba(0, 0, 0, 0.1);
  border-radius: 1rem;
}

.period-text {
  font-size: 1rem;
  font-weight: 600;
  color: #333;
}

.final-badge {
  background: #333;
  color: white;
  padding: 0.25rem 0.75rem;
  border-radius: 0.5rem;
  font-size: 0.875rem;
  font-weight: bold;
  text-transform: uppercase;
}
</style>
```

**Step 2: Commit**

```bash
git add frontend/src/components/PeriodDisplay.vue
git commit -m "feat: add PeriodDisplay component with format-specific labels"
```

---

### Task 18: Create SettingsPanel Component

**Files:**
- Create: `frontend/src/components/SettingsPanel.vue`

**Step 1: Create SettingsPanel component**

Create `frontend/src/components/SettingsPanel.vue`:
```vue
<template>
  <div class="settings-overlay" v-if="isOpen" @click.self="$emit('close')">
    <div class="settings-panel">
      <div class="panel-header">
        <h2>Game Settings</h2>
        <button class="close-btn" @click="$emit('close')">&times;</button>
      </div>

      <div class="panel-content">
        <div class="section">
          <h3>Away Team</h3>
          <input
            type="text"
            :value="awayTeam.name"
            @input="$emit('updateAway', { name: ($event.target as HTMLInputElement).value, color: awayTeam.color })"
            placeholder="Team name"
            maxlength="30"
          />
          <div class="color-picker">
            <span>Color:</span>
            <div class="color-options">
              <button
                v-for="color in colors"
                :key="color.value"
                class="color-option"
                :style="{ backgroundColor: color.value }"
                :class="{ selected: awayTeam.color === color.value }"
                @click="$emit('updateAway', { name: awayTeam.name, color: color.value })"
                :title="color.name"
              />
            </div>
          </div>
        </div>

        <div class="section">
          <h3>Home Team</h3>
          <input
            type="text"
            :value="homeTeam.name"
            @input="$emit('updateHome', { name: ($event.target as HTMLInputElement).value, color: homeTeam.color })"
            placeholder="Team name"
            maxlength="30"
          />
          <div class="color-picker">
            <span>Color:</span>
            <div class="color-options">
              <button
                v-for="color in colors"
                :key="color.value"
                class="color-option"
                :style="{ backgroundColor: color.value }"
                :class="{ selected: homeTeam.color === color.value }"
                @click="$emit('updateHome', { name: homeTeam.name, color: color.value })"
                :title="color.name"
              />
            </div>
          </div>
        </div>

        <div class="section" v-if="format !== 'none'">
          <h3>Period</h3>
          <div class="period-controls">
            <select :value="currentPeriod" @change="$emit('setPeriod', Number(($event.target as HTMLSelectElement).value))">
              <option v-for="p in periodOptions" :key="p.value" :value="p.value">
                {{ p.label }}
              </option>
            </select>
            <button class="btn secondary" @click="$emit('advancePeriod')">Next Period</button>
          </div>
        </div>

        <div class="section actions">
          <button
            v-if="status === 'active'"
            class="btn danger"
            @click="$emit('finalize')"
          >
            Finalize Game
          </button>
          <button
            v-else
            class="btn secondary"
            @click="$emit('reopen')"
          >
            Reopen Game
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { Team, GameFormat, GameStatus } from '../types/game'

const props = defineProps<{
  isOpen: boolean
  homeTeam: Team
  awayTeam: Team
  format: GameFormat
  currentPeriod: number
  status: GameStatus
}>()

defineEmits<{
  close: []
  updateHome: [{ name: string; color: string }]
  updateAway: [{ name: string; color: string }]
  advancePeriod: []
  setPeriod: [number]
  finalize: []
  reopen: []
}>()

const colors = [
  { name: 'Red', value: '#E63946' },
  { name: 'Blue', value: '#1D74F5' },
  { name: 'Green', value: '#2D6A4F' },
  { name: 'Gold', value: '#F4A261' },
  { name: 'Purple', value: '#7B2CBF' },
  { name: 'Orange', value: '#E85D04' },
  { name: 'Black', value: '#212529' },
  { name: 'White', value: '#F8F9FA' }
]

const periodOptions = computed(() => {
  const options = []
  const maxPeriods = props.format === 'halves' ? 2
    : props.format === 'quarters' ? 4
    : props.format === 'periods' ? 3
    : 9 // innings/sets

  for (let i = 1; i <= Math.max(maxPeriods + 3, props.currentPeriod + 1); i++) {
    let label = ''
    switch (props.format) {
      case 'halves':
        label = i <= 2 ? `${i === 1 ? '1st' : '2nd'} Half` : `OT ${i - 2}`
        break
      case 'quarters':
        label = i <= 4 ? `${i}${i === 1 ? 'st' : i === 2 ? 'nd' : i === 3 ? 'rd' : 'th'} Qtr` : `OT ${i - 4}`
        break
      case 'periods':
        label = i <= 3 ? `${i}${i === 1 ? 'st' : i === 2 ? 'nd' : 'rd'} Period` : `OT ${i - 3}`
        break
      case 'innings':
        label = `${i}${i === 1 ? 'st' : i === 2 ? 'nd' : i === 3 ? 'rd' : 'th'} Inning`
        break
      case 'sets':
        label = `Set ${i}`
        break
    }
    options.push({ value: i, label })
  }
  return options
})
</script>

<style scoped>
.settings-overlay {
  position: fixed;
  inset: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  justify-content: flex-end;
  z-index: 100;
}

.settings-panel {
  width: 100%;
  max-width: 320px;
  background: white;
  height: 100%;
  overflow-y: auto;
  box-shadow: -4px 0 20px rgba(0, 0, 0, 0.2);
}

.panel-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1rem;
  border-bottom: 1px solid #eee;
}

.panel-header h2 {
  margin: 0;
  font-size: 1.25rem;
}

.close-btn {
  background: none;
  border: none;
  font-size: 1.5rem;
  cursor: pointer;
  padding: 0.25rem 0.5rem;
}

.panel-content {
  padding: 1rem;
}

.section {
  margin-bottom: 1.5rem;
}

.section h3 {
  margin: 0 0 0.5rem;
  font-size: 0.875rem;
  color: #666;
  text-transform: uppercase;
}

input {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 0.5rem;
  font-size: 1rem;
  box-sizing: border-box;
}

.color-picker {
  margin-top: 0.5rem;
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.color-picker span {
  font-size: 0.875rem;
  color: #666;
}

.color-options {
  display: flex;
  gap: 0.25rem;
  flex-wrap: wrap;
}

.color-option {
  width: 2rem;
  height: 2rem;
  border-radius: 50%;
  border: 2px solid transparent;
  cursor: pointer;
}

.color-option.selected {
  border-color: #333;
  box-shadow: 0 0 0 2px white, 0 0 0 4px #333;
}

.color-option:hover {
  transform: scale(1.1);
}

.period-controls {
  display: flex;
  gap: 0.5rem;
}

.period-controls select {
  flex: 1;
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 0.5rem;
  font-size: 1rem;
}

.btn {
  padding: 0.75rem 1rem;
  border: none;
  border-radius: 0.5rem;
  font-size: 1rem;
  cursor: pointer;
  font-weight: 600;
}

.btn.secondary {
  background: #eee;
  color: #333;
}

.btn.secondary:hover {
  background: #ddd;
}

.btn.danger {
  background: #E63946;
  color: white;
  width: 100%;
}

.btn.danger:hover {
  background: #c1121f;
}

.actions {
  margin-top: 2rem;
  padding-top: 1rem;
  border-top: 1px solid #eee;
}
</style>
```

**Step 2: Commit**

```bash
git add frontend/src/components/SettingsPanel.vue
git commit -m "feat: add SettingsPanel component for game configuration"
```

---

### Task 19: Implement HomeView

**Files:**
- Modify: `frontend/src/views/HomeView.vue`

**Step 1: Implement HomeView with game creation**

Replace `frontend/src/views/HomeView.vue`:
```vue
<template>
  <div class="home">
    <h1>Scoreboard</h1>

    <form @submit.prevent="handleCreate" class="create-form">
      <div class="team-inputs">
        <div class="team-input">
          <label>Home Team</label>
          <input v-model="homeTeamName" placeholder="Home team name" maxlength="30" required />
          <div class="color-picker">
            <button
              v-for="color in colors"
              :key="color.value"
              type="button"
              class="color-option"
              :style="{ backgroundColor: color.value }"
              :class="{ selected: homeTeamColor === color.value }"
              @click="homeTeamColor = color.value"
            />
          </div>
        </div>

        <div class="team-input">
          <label>Away Team</label>
          <input v-model="awayTeamName" placeholder="Away team name" maxlength="30" required />
          <div class="color-picker">
            <button
              v-for="color in colors"
              :key="color.value"
              type="button"
              class="color-option"
              :style="{ backgroundColor: color.value }"
              :class="{ selected: awayTeamColor === color.value }"
              @click="awayTeamColor = color.value"
            />
          </div>
        </div>
      </div>

      <div class="format-select">
        <label>Game Format</label>
        <select v-model="format">
          <option value="quarters">Quarters (Basketball, Football)</option>
          <option value="halves">Halves (Soccer)</option>
          <option value="periods">Periods (Hockey)</option>
          <option value="innings">Innings (Baseball)</option>
          <option value="sets">Sets (Volleyball, Tennis)</option>
          <option value="none">None (Simple score)</option>
        </select>
      </div>

      <button type="submit" class="create-btn" :disabled="creating">
        {{ creating ? 'Creating...' : 'Create Game' }}
      </button>

      <p v-if="error" class="error">{{ error }}</p>
    </form>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import type { GameFormat } from '../types/game'
import { createGame } from '../api/client'
import { useOwnership } from '../composables/useOwnership'

const router = useRouter()
const { addOwnedGame } = useOwnership()

const homeTeamName = ref('')
const homeTeamColor = ref('#E63946')
const awayTeamName = ref('')
const awayTeamColor = ref('#1D74F5')
const format = ref<GameFormat>('quarters')
const creating = ref(false)
const error = ref('')

const colors = [
  { name: 'Red', value: '#E63946' },
  { name: 'Blue', value: '#1D74F5' },
  { name: 'Green', value: '#2D6A4F' },
  { name: 'Gold', value: '#F4A261' },
  { name: 'Purple', value: '#7B2CBF' },
  { name: 'Orange', value: '#E85D04' },
  { name: 'Black', value: '#212529' },
  { name: 'White', value: '#F8F9FA' }
]

async function handleCreate() {
  try {
    creating.value = true
    error.value = ''

    const game = await createGame({
      homeTeam: { name: homeTeamName.value.trim(), color: homeTeamColor.value },
      awayTeam: { name: awayTeamName.value.trim(), color: awayTeamColor.value },
      format: format.value
    })

    addOwnedGame(game.id)
    router.push(`/game/${game.id}`)
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Failed to create game'
  } finally {
    creating.value = false
  }
}
</script>

<style scoped>
.home {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 2rem;
  background: #f5f5f5;
}

h1 {
  font-size: 2.5rem;
  margin-bottom: 2rem;
  color: #333;
}

.create-form {
  background: white;
  padding: 2rem;
  border-radius: 1rem;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.1);
  width: 100%;
  max-width: 500px;
}

.team-inputs {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
  margin-bottom: 1.5rem;
}

.team-input label {
  display: block;
  font-weight: 600;
  margin-bottom: 0.5rem;
  color: #333;
}

.team-input input {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 0.5rem;
  font-size: 1rem;
  box-sizing: border-box;
}

.color-picker {
  display: flex;
  gap: 0.5rem;
  margin-top: 0.5rem;
}

.color-option {
  width: 2rem;
  height: 2rem;
  border-radius: 50%;
  border: 2px solid transparent;
  cursor: pointer;
}

.color-option.selected {
  border-color: #333;
  box-shadow: 0 0 0 2px white, 0 0 0 4px #333;
}

.format-select {
  margin-bottom: 1.5rem;
}

.format-select label {
  display: block;
  font-weight: 600;
  margin-bottom: 0.5rem;
  color: #333;
}

.format-select select {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 0.5rem;
  font-size: 1rem;
  background: white;
}

.create-btn {
  width: 100%;
  padding: 1rem;
  background: #1D74F5;
  color: white;
  border: none;
  border-radius: 0.5rem;
  font-size: 1.125rem;
  font-weight: 600;
  cursor: pointer;
}

.create-btn:hover:not(:disabled) {
  background: #1557b0;
}

.create-btn:disabled {
  opacity: 0.7;
  cursor: not-allowed;
}

.error {
  color: #E63946;
  margin-top: 1rem;
  text-align: center;
}
</style>
```

**Step 2: Commit**

```bash
git add frontend/src/views/HomeView.vue
git commit -m "feat: implement HomeView with game creation form"
```

---

### Task 20: Implement GameView

**Files:**
- Modify: `frontend/src/views/GameView.vue`

**Step 1: Implement GameView**

Replace `frontend/src/views/GameView.vue`:
```vue
<template>
  <div class="game-view" v-if="!loading && !error && game">
    <TeamScore
      :team="game.awayTeam"
      :is-owner="isOwner"
      :is-final="game.status === 'final'"
      :show-settings="true"
      @increment="incrementScore('away')"
      @decrement="decrementScore('away')"
      @open-settings="settingsOpen = true"
    />

    <div class="middle-bar">
      <PeriodDisplay
        :format="game.format"
        :current-period="game.currentPeriod"
        :is-final="game.status === 'final'"
      />
      <button class="refresh-btn" @click="refresh" :title="connected ? 'Connected' : 'Reconnect'">
        <svg
          width="24"
          height="24"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          :class="{ disconnected: !connected }"
        >
          <path d="M23 4v6h-6M1 20v-6h6"/>
          <path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"/>
        </svg>
      </button>
    </div>

    <TeamScore
      :team="game.homeTeam"
      :is-owner="isOwner"
      :is-final="game.status === 'final'"
      @increment="incrementScore('home')"
      @decrement="decrementScore('home')"
    />

    <SettingsPanel
      v-if="isOwner"
      :is-open="settingsOpen"
      :home-team="game.homeTeam"
      :away-team="game.awayTeam"
      :format="game.format"
      :current-period="game.currentPeriod"
      :status="game.status"
      @close="settingsOpen = false"
      @update-home="handleUpdateHome"
      @update-away="handleUpdateAway"
      @advance-period="advancePeriod"
      @set-period="setPeriod"
      @finalize="finalizeGame"
      @reopen="reopenGame"
    />
  </div>

  <div class="loading" v-else-if="loading">
    <p>Loading game...</p>
  </div>

  <div class="error-view" v-else-if="error">
    <h1>Game Not Found</h1>
    <p>{{ error }}</p>
    <RouterLink to="/">Create a new game</RouterLink>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute } from 'vue-router'
import TeamScore from '../components/TeamScore.vue'
import PeriodDisplay from '../components/PeriodDisplay.vue'
import SettingsPanel from '../components/SettingsPanel.vue'
import { useGame } from '../composables/useGame'
import { useOwnership } from '../composables/useOwnership'

const route = useRoute()
const gameId = computed(() => route.params.id as string)

const {
  game,
  loading,
  error,
  connected,
  incrementScore,
  decrementScore,
  updateTeam,
  advancePeriod,
  setPeriod,
  finalizeGame,
  reopenGame,
  refresh
} = useGame(gameId.value)

const { isOwner: checkOwner } = useOwnership()
const isOwner = computed(() => checkOwner(gameId.value))

const settingsOpen = ref(false)

function handleUpdateHome(update: { name: string; color: string }) {
  updateTeam('home', update.name, update.color)
}

function handleUpdateAway(update: { name: string; color: string }) {
  updateTeam('away', update.name, update.color)
}
</script>

<style scoped>
.game-view {
  height: 100vh;
  display: flex;
  flex-direction: column;
}

.middle-bar {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 1rem;
  padding: 0.5rem;
  background: linear-gradient(to bottom, rgba(0,0,0,0.1), rgba(0,0,0,0.1));
  position: relative;
  z-index: 10;
}

.refresh-btn {
  background: white;
  border: none;
  border-radius: 50%;
  width: 3rem;
  height: 3rem;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.2);
}

.refresh-btn:hover {
  background: #f5f5f5;
}

.refresh-btn svg {
  color: #333;
}

.refresh-btn svg.disconnected {
  color: #E63946;
}

.loading,
.error-view {
  height: 100vh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 1rem;
}

.error-view h1 {
  color: #E63946;
}

.error-view a {
  color: #1D74F5;
}
</style>
```

**Step 2: Commit**

```bash
git add frontend/src/views/GameView.vue
git commit -m "feat: implement GameView with live updates and owner controls"
```

---

## Phase 7: Integration

### Task 21: Serve Frontend from Go

**Files:**
- Modify: `main.go`
- Create: `.gitignore`

**Step 1: Update main.go to serve static files**

Replace `main.go`:
```go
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

	// Serve frontend
	distFS, err := fs.Sub(frontendFS, "frontend/dist")
	if err != nil {
		log.Fatal("Failed to load frontend:", err)
	}

	fileServer := http.FileServer(http.FS(distFS))

	// SPA fallback: serve index.html for non-API, non-file routes
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Try to serve the file
		path := r.URL.Path
		if path == "/" {
			path = "/index.html"
		}

		// Check if file exists
		if f, err := distFS.Open(path[1:]); err == nil {
			f.Close()
			fileServer.ServeHTTP(w, r)
			return
		}

		// Serve index.html for SPA routes
		r.URL.Path = "/"
		fileServer.ServeHTTP(w, r)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Scoreboard server starting on http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
```

**Step 2: Create .gitignore**

Create `.gitignore`:
```
# Binaries
scoreboard
*.exe

# Dependencies
frontend/node_modules/

# Build output
frontend/dist/

# IDE
.idea/
.vscode/
*.swp

# OS
.DS_Store
```

**Step 3: Build frontend**

Run:
```bash
cd /home/andrew/dev/scoreboard/frontend
npm run build
```

Expected: Creates `frontend/dist/` directory

**Step 4: Build and test complete application**

Run:
```bash
cd /home/andrew/dev/scoreboard
go build -o scoreboard .
```

Expected: Creates `scoreboard` binary

**Step 5: Commit**

```bash
git add main.go .gitignore
git commit -m "feat: serve Vue frontend from Go binary with SPA routing"
```

---

### Task 22: Add Development Proxy for Vite

**Files:**
- Modify: `frontend/vite.config.ts`

**Step 1: Configure Vite proxy for development**

Replace `frontend/vite.config.ts`:
```typescript
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  server: {
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true
      }
    }
  }
})
```

**Step 2: Commit**

```bash
git add frontend/vite.config.ts
git commit -m "feat: add Vite proxy for API during development"
```

---

### Task 23: Final Testing

**Step 1: Run all Go tests**

Run: `go test ./... -v`
Expected: All tests PASS

**Step 2: Build frontend**

Run:
```bash
cd /home/andrew/dev/scoreboard/frontend
npm run build
```

Expected: Build succeeds

**Step 3: Build and run complete application**

Run:
```bash
cd /home/andrew/dev/scoreboard
go build -o scoreboard .
./scoreboard &
sleep 2
curl -s http://localhost:8080 | grep -o "<title>.*</title>"
curl -s http://localhost:8080/api/games -X POST -H "Content-Type: application/json" -d '{"homeTeam":{"name":"Home","color":"#F00"},"awayTeam":{"name":"Away","color":"#00F"},"format":"quarters"}' | head -100
pkill scoreboard
```

Expected: Returns HTML title and created game JSON

**Step 4: Final commit**

```bash
git add -A
git status
# If any uncommitted changes:
git commit -m "chore: final cleanup"
```

---

## Summary

This plan implements the complete Scoreboard application:

1. **Backend (Go)**
   - In-memory game store with mutex protection
   - REST API for CRUD operations
   - SSE broker for real-time updates
   - Static file serving for Vue SPA

2. **Frontend (Vue + TypeScript)**
   - Vue Router for SPA navigation
   - Composables for game state and ownership
   - Responsive UI matching the mockup
   - Owner-only controls (settings, score buttons)

3. **Key Features**
   - Browser-based ownership via localStorage
   - Real-time updates via Server-Sent Events
   - Multiple game formats (quarters, halves, periods, etc.)
   - Game finalization with owner undo capability
