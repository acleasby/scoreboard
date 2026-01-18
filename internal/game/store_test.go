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
