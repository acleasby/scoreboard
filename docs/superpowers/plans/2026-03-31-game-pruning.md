# Game Pruning Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Automatically remove games that have not been updated for 10 days when the game list is requested.

**Architecture:** Add a `Prune(maxAge time.Duration)` method to `Store` that deletes stale games under a write lock, then call it at the start of `List()` before acquiring the read lock. The 10-day threshold lives as a named constant `StaleGameAge` in the store package.

**Tech Stack:** Go standard library (`time`, `sync`)

---

### Task 1: Add pruning to the game store (TDD)

**Files:**
- Modify: `internal/game/store_test.go`
- Modify: `internal/game/store.go`

- [ ] **Step 1: Write three failing tests in `store_test.go`**

Add at the bottom of `internal/game/store_test.go`:

```go
func TestListPrunesStaleGames(t *testing.T) {
	store := NewStore()
	home := Team{Name: "Home", Color: "#F00", Score: 0}
	away := Team{Name: "Away", Color: "#00F", Score: 0}

	g := store.Create(home, away, FormatHalves)
	// Backdate UpdatedAt to 11 days ago (stale)
	store.games[g.ID].UpdatedAt = time.Now().Add(-11 * 24 * time.Hour)

	games := store.List(10)
	if len(games) != 0 {
		t.Errorf("expected stale game to be pruned, got %d games", len(games))
	}
}

func TestListRetainsFreshGames(t *testing.T) {
	store := NewStore()
	home := Team{Name: "Home", Color: "#F00", Score: 0}
	away := Team{Name: "Away", Color: "#00F", Score: 0}

	store.Create(home, away, FormatHalves)

	games := store.List(10)
	if len(games) != 1 {
		t.Errorf("expected fresh game to survive, got %d games", len(games))
	}
}

func TestListPrunesMixedGames(t *testing.T) {
	store := NewStore()
	home := Team{Name: "Home", Color: "#F00", Score: 0}
	away := Team{Name: "Away", Color: "#00F", Score: 0}

	stale := store.Create(home, away, FormatHalves)
	store.games[stale.ID].UpdatedAt = time.Now().Add(-11 * 24 * time.Hour)

	fresh := store.Create(home, away, FormatQuarters)

	games := store.List(10)
	if len(games) != 1 {
		t.Fatalf("expected 1 game, got %d", len(games))
	}
	if games[0].ID != fresh.ID {
		t.Errorf("expected fresh game %s, got %s", fresh.ID, games[0].ID)
	}
}
```

- [ ] **Step 2: Run the tests to verify they fail**

```bash
go test ./internal/game/... -run "TestListPrunesStaleGames|TestListRetainsFreshGames|TestListPrunesMixedGames" -v
```

Expected output: all three tests FAIL (the stale game is not pruned yet, so counts are wrong).

- [ ] **Step 3: Add `StaleGameAge`, `Prune`, and update `List` in `store.go`**

Replace the current `List` function and add the constant and `Prune` method. The final state of `store.go` should be:

```go
package game

import (
	"sort"
	"sync"
	"time"
)

const StaleGameAge = 10 * 24 * time.Hour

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
	s.Prune(StaleGameAge)
	s.mu.RLock()
	defer s.mu.RUnlock()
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
```

- [ ] **Step 4: Run all store tests to verify they pass**

```bash
go test ./internal/game/... -v
```

Expected: all tests PASS.

- [ ] **Step 5: Run the full test suite**

```bash
go test ./...
```

Expected: all tests PASS with no failures.

- [ ] **Step 6: Commit**

```bash
git add internal/game/store.go internal/game/store_test.go
git commit -m "feat: prune stale games (10d) on list"
```
