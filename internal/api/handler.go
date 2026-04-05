package api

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

func (h *Handler) broadcastUpdate(g *game.Game) {
	data, _ := json.Marshal(g)
	h.broker.Broadcast(g.ID, data)
}

type CreateGameRequest struct {
	HomeTeam game.Team       `json:"homeTeam"`
	AwayTeam game.Team       `json:"awayTeam"`
	Format   game.GameFormat `json:"format"`
}

type UpdateGameRequest struct {
	HomeTeam      *game.Team       `json:"homeTeam,omitempty"`
	AwayTeam      *game.Team       `json:"awayTeam,omitempty"`
	CurrentPeriod *int             `json:"currentPeriod,omitempty"`
	Status        *game.GameStatus `json:"status,omitempty"`
}

type UpdateScoreRequest struct {
	Team  string `json:"team"`            // "home" or "away"
	Delta int    `json:"delta"`           // 1 or -1
	Score *int   `json:"score,omitempty"` // absolute score; if present, overrides delta
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/games", h.listGames)
	mux.HandleFunc("POST /api/games", h.createGame)
	mux.HandleFunc("GET /api/games/{id}", h.getGame)
	mux.HandleFunc("PATCH /api/games/{id}", h.updateGame)
	mux.HandleFunc("POST /api/games/{id}/score", h.updateScore)
	mux.HandleFunc("GET /api/games/{id}/events", h.streamEvents)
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
	h.broadcastUpdate(g)
	writeJSON(w, http.StatusCreated, g)
}

func (h *Handler) getGame(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	g, ok := h.store.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "game not found")
		return
	}
	writeJSON(w, http.StatusOK, g)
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
	h.broadcastUpdate(updated)
	writeJSON(w, http.StatusOK, updated)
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
		if req.Score != nil {
			if *req.Score < 0 {
				writeError(w, http.StatusBadRequest, "score cannot be negative")
				return
			}
			g.HomeTeam.Score = *req.Score
		} else {
			newScore := g.HomeTeam.Score + req.Delta
			if newScore >= 0 {
				g.HomeTeam.Score = newScore
			}
		}
	case "away":
		if req.Score != nil {
			if *req.Score < 0 {
				writeError(w, http.StatusBadRequest, "score cannot be negative")
				return
			}
			g.AwayTeam.Score = *req.Score
		} else {
			newScore := g.AwayTeam.Score + req.Delta
			if newScore >= 0 {
				g.AwayTeam.Score = newScore
			}
		}
	default:
		writeError(w, http.StatusBadRequest, "team must be 'home' or 'away'")
		return
	}

	updated, _ := h.store.Update(g)
	h.broadcastUpdate(updated)
	writeJSON(w, http.StatusOK, updated)
}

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

func (h *Handler) listGames(w http.ResponseWriter, r *http.Request) {
	games := h.store.List(10)
	writeJSON(w, http.StatusOK, games)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
