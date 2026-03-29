# Game List on Home Screen Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a list of up to 10 recent games below the Create Game button on the home screen, sorted by most recently updated, so users can navigate directly to an existing game.

**Architecture:** A new `UpdatedAt` field on `Game` tracks the last modification time; `Store.List()` returns games sorted by it descending. A new `GET /api/games` endpoint exposes the list, and `HomeView.vue` fetches it on mount and renders compact clickable rows.

**Tech Stack:** Go 1.21 (backend), Vue 3 + TypeScript (frontend), `sort` stdlib (Go sorting)

---

## File Map

| File | Change |
|------|--------|
| `internal/game/types.go` | Add `UpdatedAt` field; set in `NewGame()` |
| `internal/game/types_test.go` | Add test for `UpdatedAt` set on creation |
| `internal/game/store.go` | Set `UpdatedAt` in `Update()`; add `List()` |
| `internal/game/store_test.go` | Add tests for `UpdatedAt` on update and `List()` |
| `internal/api/handler.go` | Add `listGames` handler; register route |
| `internal/api/handler_test.go` | Add tests for `GET /api/games` |
| `frontend/src/types/game.ts` | Add `updatedAt: string` to `Game` interface |
| `frontend/src/api/client.ts` | Add `listGames()` function |
| `frontend/src/views/HomeView.vue` | Fetch and render game list on mount |

---

## Task 1: Add `UpdatedAt` to the Game struct

**Files:**
- Modify: `internal/game/types.go`
- Modify: `internal/game/types_test.go`

- [ ] **Step 1: Add `UpdatedAt` field to `Game` and set it in `NewGame()`**

Replace the `Game` struct and `NewGame` function in `internal/game/types.go`:

```go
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
```

- [ ] **Step 2: Write the failing test for `UpdatedAt` in `types_test.go`**

Add this test to `internal/game/types_test.go`:

```go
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
```

Also add `"time"` to the imports in `types_test.go`:

```go
import (
	"testing"
	"time"
)
```

- [ ] **Step 3: Run the tests**

```bash
go test ./internal/game/...
```

Expected: all pass (the test in Step 2 tests the code written in Step 1).

- [ ] **Step 4: Commit**

```bash
git add internal/game/types.go internal/game/types_test.go
git commit -m "feat: add UpdatedAt field to Game, set on creation"
```

---

## Task 2: Set `UpdatedAt` on update and add `Store.List()`

**Files:**
- Modify: `internal/game/store.go`
- Modify: `internal/game/store_test.go`

- [ ] **Step 1: Write the failing tests**

Add to `internal/game/store_test.go`:

```go
import (
	"testing"
	"time"
)
```

(Replace the existing `import "testing"` with the above.)

Then add these two tests:

```go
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
```

- [ ] **Step 2: Run tests to confirm they fail**

```bash
go test ./internal/game/...
```

Expected: compile error — `store.List undefined`.

- [ ] **Step 3: Implement `UpdatedAt` in `Update()` and add `List()`**

Replace the contents of `internal/game/store.go` with:

```go
package game

import (
	"sort"
	"sync"
	"time"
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

func (s *Store) List(limit int) []Game {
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

- [ ] **Step 4: Run tests**

```bash
go test ./internal/game/...
```

Expected: all pass.

- [ ] **Step 5: Commit**

```bash
git add internal/game/store.go internal/game/store_test.go
git commit -m "feat: set UpdatedAt on store update, add Store.List()"
```

---

## Task 3: Add `GET /api/games` endpoint

**Files:**
- Modify: `internal/api/handler.go`
- Modify: `internal/api/handler_test.go`

- [ ] **Step 1: Write the failing tests**

Add to `internal/api/handler_test.go`:

```go
func TestListGames(t *testing.T) {
	store := game.NewStore()
	broker := sse.NewBroker()
	go broker.Run()
	handler := NewHandler(store, broker)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	home := game.Team{Name: "Home", Color: "#F00", Score: 0}
	away := game.Team{Name: "Away", Color: "#00F", Score: 0}
	store.Create(home, away, game.FormatHalves)
	store.Create(home, away, game.FormatQuarters)

	req := httptest.NewRequest("GET", "/api/games", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp []game.Game
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if len(resp) != 2 {
		t.Errorf("expected 2 games, got %d", len(resp))
	}
}

func TestListGamesEmpty(t *testing.T) {
	store := game.NewStore()
	broker := sse.NewBroker()
	go broker.Run()
	handler := NewHandler(store, broker)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	req := httptest.NewRequest("GET", "/api/games", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}

	var resp []game.Game
	json.NewDecoder(rec.Body).Decode(&resp)
	if len(resp) != 0 {
		t.Errorf("expected empty list, got %d", len(resp))
	}
}
```

- [ ] **Step 2: Run tests to confirm they fail**

```bash
go test ./internal/api/...
```

Expected: both new tests fail with 404 (route not registered yet).

- [ ] **Step 3: Add the handler and register the route**

In `internal/api/handler.go`, add the `listGames` method before `writeJSON`:

```go
func (h *Handler) listGames(w http.ResponseWriter, r *http.Request) {
	games := h.store.List(10)
	writeJSON(w, http.StatusOK, games)
}
```

In `RegisterRoutes`, add the new route as the first line:

```go
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/games", h.listGames)
	mux.HandleFunc("POST /api/games", h.createGame)
	mux.HandleFunc("GET /api/games/{id}", h.getGame)
	mux.HandleFunc("PATCH /api/games/{id}", h.updateGame)
	mux.HandleFunc("POST /api/games/{id}/score", h.updateScore)
	mux.HandleFunc("GET /api/games/{id}/events", h.streamEvents)
}
```

- [ ] **Step 4: Run all backend tests**

```bash
go test ./...
```

Expected: all pass.

- [ ] **Step 5: Commit**

```bash
git add internal/api/handler.go internal/api/handler_test.go
git commit -m "feat: add GET /api/games endpoint returning up to 10 games"
```

---

## Task 4: Update frontend types and API client

**Files:**
- Modify: `frontend/src/types/game.ts`
- Modify: `frontend/src/api/client.ts`

- [ ] **Step 1: Add `updatedAt` to the `Game` interface**

In `frontend/src/types/game.ts`, add `updatedAt: string` to the `Game` interface:

```typescript
export interface Game {
  id: string
  homeTeam: Team
  awayTeam: Team
  format: GameFormat
  currentPeriod: number
  status: GameStatus
  createdAt: string
  updatedAt: string
}
```

- [ ] **Step 2: Add `listGames()` to the API client**

In `frontend/src/api/client.ts`, add after `getGame`:

```typescript
export async function listGames(): Promise<Game[]> {
  const response = await fetch(`${API_BASE}/games`)
  return handleResponse<Game[]>(response)
}
```

- [ ] **Step 3: Type-check**

```bash
cd frontend && vue-tsc -b
```

Expected: no errors.

- [ ] **Step 4: Commit**

```bash
git add frontend/src/types/game.ts frontend/src/api/client.ts
git commit -m "feat: add updatedAt to Game type and listGames API client"
```

---

## Task 5: Add game list to HomeView

**Files:**
- Modify: `frontend/src/views/HomeView.vue`

- [ ] **Step 1: Update the script block**

Replace the `<script setup lang="ts">` block in `frontend/src/views/HomeView.vue` with:

```typescript
<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { createGame, listGames } from '../api/client'
import { useOwnership } from '../composables/useOwnership'
import { useTeams } from '../composables/useTeams'
import type { GameFormat, Game } from '../types/game'

const router = useRouter()
const { addOwnedGame } = useOwnership()
const { getSavedTeams, saveTeam } = useTeams()

const savedTeams = ref(getSavedTeams())

const colors = [
  { name: 'Red', value: '#E63946' },
  { name: 'Blue', value: '#1D74F5' },
  { name: 'Green', value: '#2A9D8F' },
  { name: 'Gold', value: '#E9C46A' },
  { name: 'Purple', value: '#7B2CBF' },
  { name: 'Orange', value: '#F4A261' },
  { name: 'Black', value: '#264653' },
  { name: 'White', value: '#F1FAEE' }
]

const awayName = ref('Away')
const awayColor = ref('#1D74F5')
const homeName = ref('Home')
const homeColor = ref('#E63946')
const format = ref<GameFormat>('quarters')
const loading = ref(false)
const error = ref<string | null>(null)
const recentGames = ref<Game[]>([])

const canCreate = computed(() => {
  return awayName.value.trim() && homeName.value.trim()
})

onMounted(async () => {
  try {
    recentGames.value = await listGames()
  } catch {
    // best-effort — silently ignore
  }
})

async function handleCreateGame() {
  if (!canCreate.value) return

  loading.value = true
  error.value = null

  try {
    const game = await createGame({
      homeTeam: { name: homeName.value.trim(), color: homeColor.value },
      awayTeam: { name: awayName.value.trim(), color: awayColor.value },
      format: format.value
    })

    addOwnedGame(game.id)
    saveTeam(awayName.value.trim(), awayColor.value)
    saveTeam(homeName.value.trim(), homeColor.value)
    router.push(`/game/${game.id}`)
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Failed to create game'
    loading.value = false
  }
}

function periodLabel(game: Game): string {
  const p = game.currentPeriod
  switch (game.format) {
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
    case 'innings': {
      const suffix = p === 1 ? 'st' : p === 2 ? 'nd' : p === 3 ? 'rd' : 'th'
      return `${p}${suffix} Inning`
    }
    case 'sets':
      return `Set ${p}`
    default:
      return ''
  }
}

function gameMeta(game: Game): string {
  const period = periodLabel(game)
  const fmt = game.format !== 'none'
    ? game.format.charAt(0).toUpperCase() + game.format.slice(1)
    : ''
  if (period && fmt) return `${period} · ${fmt}`
  if (fmt) return fmt
  return ''
}
</script>
```

- [ ] **Step 2: Add game list to the template**

In the `<template>`, add the following block directly after `<p class="error" v-if="error">{{ error }}</p>` and inside the `<div class="form" v-if="!loading">`:

```html
      <template v-if="recentGames.length">
        <div class="games-divider">
          <span class="divider-line" />
          <span class="divider-label">or join an ongoing game</span>
          <span class="divider-line" />
        </div>

        <div class="game-list">
          <button
            v-for="game in recentGames"
            :key="game.id"
            class="game-row"
            @click="router.push(`/game/${game.id}`)"
          >
            <span class="game-row-left">
              <span class="game-dot" :style="{ backgroundColor: game.awayTeam.color }" />
              <strong>{{ game.awayTeam.name }}</strong>
              <span class="vs">vs</span>
              <strong>{{ game.homeTeam.name }}</strong>
            </span>
            <span class="game-row-right">
              <span class="game-score">{{ game.awayTeam.score }} – {{ game.homeTeam.score }}</span>
              <span class="game-meta" v-if="gameMeta(game)">{{ gameMeta(game) }}</span>
              <span
                class="game-status"
                :class="game.status === 'active' ? 'status-live' : 'status-final'"
              >
                {{ game.status === 'active' ? 'Live' : 'Final' }}
              </span>
            </span>
          </button>
        </div>
      </template>
```

- [ ] **Step 3: Add styles**

In the `<style scoped>` block, add at the end (before the closing `</style>`):

```css
.games-divider {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.divider-line {
  flex: 1;
  height: 1px;
  background: #e5e5e5;
}

.divider-label {
  font-size: 0.75rem;
  color: #999;
  white-space: nowrap;
}

.game-list {
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
}

.game-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0.6rem 0.875rem;
  background: #f8f8f8;
  border: 1px solid #e5e5e5;
  border-radius: 0.5rem;
  cursor: pointer;
  font-size: 0.82rem;
  color: #333;
  text-align: left;
  width: 100%;
}

.game-row:hover {
  background: #f0f0f0;
  border-color: #ccc;
}

.game-row-left {
  display: flex;
  align-items: center;
  gap: 0.45rem;
}

.game-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

.vs {
  color: #aaa;
}

.game-row-right {
  display: flex;
  align-items: center;
  gap: 0.6rem;
}

.game-score {
  font-size: 0.95rem;
  font-weight: 700;
  color: #111;
  letter-spacing: 0.03em;
}

.game-meta {
  color: #999;
  font-size: 0.72rem;
}

.game-status {
  border-radius: 4px;
  padding: 0.1rem 0.35rem;
  font-size: 0.68rem;
  font-weight: 600;
  text-transform: uppercase;
}

.status-live {
  background: rgba(42, 157, 143, 0.1);
  color: #2A9D8F;
}

.status-final {
  background: rgba(102, 102, 102, 0.1);
  color: #888;
}
```

- [ ] **Step 4: Type-check and build**

```bash
cd frontend && vue-tsc -b && npm run build
```

Expected: no errors, build succeeds.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/views/HomeView.vue
git commit -m "feat: show recent games list on home screen"
```

---

## Self-Review

**Spec coverage check:**
- ✅ Show up to 10 games → `Store.List(10)` + `GET /api/games`
- ✅ Active and final games shown → no filter in `List()`
- ✅ Score shown → `game.awayTeam.score – game.homeTeam.score`
- ✅ Sport/format shown → `gameMeta()` includes capitalized format name
- ✅ Period shown → `gameMeta()` includes `periodLabel()`
- ✅ Whether game is complete → Live/Final badge
- ✅ Sorted by most recently updated → `sort.Slice` by `UpdatedAt` desc
- ✅ Below Create Game button → template placement
- ✅ Clicking navigates to game → `router.push('/game/' + game.id)`
- ✅ `format: none` handled → `gameMeta()` returns empty string; `v-if` hides it
