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

func TestNewGameSetsUpdatedAt(t *testing.T) {
	home := Team{Name: "Home", Color: "#F00", Score: 0}
	away := Team{Name: "Away", Color: "#00F", Score: 0}

	before := time.Now()
	g := NewGame(home, away, FormatHalves)
	after := time.Now()

	if g.UpdatedAt.IsZero() {
		t.Error("expected UpdatedAt to be set")
	}
	if g.UpdatedAt.Before(before) || g.UpdatedAt.After(after) {
		t.Errorf("expected UpdatedAt between %v and %v, got %v", before, after, g.UpdatedAt)
	}
}
