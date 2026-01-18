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
	Team  string `json:"team"`  // "home" or "away"
	Delta int    `json:"delta"` // 1 or -1
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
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
