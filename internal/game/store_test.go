package game

import (
	"testing"
	"time"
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

func TestStoreUpdateSetsUpdatedAt(t *testing.T) {
	store := NewStore()
	home := Team{Name: "Home", Color: "#F00", Score: 0}
	away := Team{Name: "Away", Color: "#00F", Score: 0}
	g := store.Create(home, away, FormatHalves)
	original := g.UpdatedAt

	time.Sleep(time.Millisecond)
	g.HomeTeam.Score = 5
	updated, ok := store.Update(g)

	if !ok {
		t.Fatal("expected update to succeed")
	}
	if !updated.UpdatedAt.After(original) {
		t.Errorf("expected UpdatedAt to advance after update, got %v (was %v)", updated.UpdatedAt, original)
	}
}

func TestStoreList(t *testing.T) {
	store := NewStore()
	home := Team{Name: "Home", Color: "#F00", Score: 0}
	away := Team{Name: "Away", Color: "#00F", Score: 0}

	g1 := store.Create(home, away, FormatHalves)
	time.Sleep(time.Millisecond)
	store.Create(home, away, FormatQuarters) // g2

	// Update g1 to make it the most recently updated
	time.Sleep(time.Millisecond)
	g1.HomeTeam.Score = 1
	store.Update(g1)

	games := store.List(10)

	if len(games) != 2 {
		t.Fatalf("expected 2 games, got %d", len(games))
	}
	if games[0].ID != g1.ID {
		t.Errorf("expected g1 first (most recently updated), got %s", games[0].ID)
	}
}

func TestStoreListLimit(t *testing.T) {
	store := NewStore()
	home := Team{Name: "Home", Color: "#F00", Score: 0}
	away := Team{Name: "Away", Color: "#00F", Score: 0}

	for i := 0; i < 5; i++ {
		store.Create(home, away, FormatHalves)
	}

	games := store.List(3)
	if len(games) != 3 {
		t.Errorf("expected 3 games, got %d", len(games))
	}
}

func TestStoreListEmpty(t *testing.T) {
	store := NewStore()
	games := store.List(10)
	if len(games) != 0 {
		t.Errorf("expected empty list, got %d", len(games))
	}
}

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
