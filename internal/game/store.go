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
