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
	UpdatedAt     time.Time  `json:"updatedAt"`
}

func NewGame(home, away Team, format GameFormat) *Game {
	period := 1
	if format == FormatNone {
		period = 0
	}
	now := time.Now()
	return &Game{
		ID:            generateID(),
		HomeTeam:      home,
		AwayTeam:      away,
		Format:        format,
		CurrentPeriod: period,
		Status:        StatusActive,
		CreatedAt:     now,
		UpdatedAt:     now,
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
