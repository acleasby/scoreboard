package game

import (
	"sort"
	"sync"
	"time"
)

const StaleGameAge = 10 * 24 * time.Hour // 10 days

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
	game.UpdatedAt = time.Now()
	s.games[game.ID] = game
	copy := *game
	return &copy, true
}

func (s *Store) Prune(maxAge time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, g := range s.games {
		if time.Since(g.UpdatedAt) > maxAge {
			delete(s.games, id)
		}
	}
}

func (s *Store) List(limit int) []Game {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Prune stale games before building the result
	for id, g := range s.games {
		if time.Since(g.UpdatedAt) > StaleGameAge {
			delete(s.games, id)
		}
	}
	games := make([]Game, 0, len(s.games))
	for _, g := range s.games {
		copy := *g
		games = append(games, copy)
	}
	sort.Slice(games, func(i, j int) bool {
		return games[i].UpdatedAt.After(games[j].UpdatedAt)
	})
	if limit > 0 && len(games) > limit {
		games = games[:limit]
	}
	return games
}
