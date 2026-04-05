# Offline & Pending Feedback Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add optimistic score updates with offline queuing, a per-team NOT SYNCED badge, a settings request queue with pending indicator, and an error toast with Retry to give the game owner clear feedback when the network is unavailable.

**Architecture:** Score updates fire independent idempotent absolute-value syncs (separate from the settings queue, so score taps never block settings or vice versa). Settings mutations go through a FIFO queue that drains sequentially. Both systems detect offline state via `navigator.onLine` and resume on the `window` `online` event.

**Tech Stack:** Go (net/http), Vue 3 Composition API, TypeScript, native `fetch` + SSE

---

## File Map

| File | Change |
|------|--------|
| `internal/api/handler.go` | Add `Score *int` to `UpdateScoreRequest`; handle absolute score in `updateScore` |
| `internal/api/handler_test.go` | Add tests for absolute score endpoint |
| `frontend/src/types/game.ts` | Add `SetScoreRequest` interface |
| `frontend/src/api/client.ts` | Add `setScore` function |
| `frontend/src/composables/useGame.ts` | Full rewrite: score sync, settings queue, offline detection, callbacks |
| `frontend/src/components/TeamScore.vue` | Add `scoreUnsynced` prop + NOT SYNCED badge |
| `frontend/src/components/SettingsPanel.vue` | Add `disabled` prop |
| `frontend/src/views/GameView.vue` | Status bar spinner, toast with Retry, wire all new props |

---

### Task 1: Backend — absolute score endpoint

**Files:**
- Modify: `internal/api/handler.go`
- Modify: `internal/api/handler_test.go`

- [ ] **Step 1: Write failing tests**

Add to `internal/api/handler_test.go`:

```go
func TestUpdateScoreAbsolute(t *testing.T) {
	store := game.NewStore()
	broker := sse.NewBroker()
	go broker.Run()
	handler := NewHandler(store, broker)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	home := game.Team{Name: "Home", Color: "#F00", Score: 0}
	away := game.Team{Name: "Away", Color: "#00F", Score: 0}
	created := store.Create(home, away, game.FormatHalves)

	score := 7
	body, _ := json.Marshal(map[string]interface{}{"team": "home", "score": score})
	req := httptest.NewRequest("POST", "/api/games/"+created.ID+"/score", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp game.Game
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp.HomeTeam.Score != 7 {
		t.Errorf("expected home score 7, got %d", resp.HomeTeam.Score)
	}
}

func TestUpdateScoreAbsoluteNegativeRejected(t *testing.T) {
	store := game.NewStore()
	broker := sse.NewBroker()
	go broker.Run()
	handler := NewHandler(store, broker)
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	home := game.Team{Name: "Home", Color: "#F00", Score: 5}
	away := game.Team{Name: "Away", Color: "#00F", Score: 0}
	created := store.Create(home, away, game.FormatHalves)

	score := -1
	body, _ := json.Marshal(map[string]interface{}{"team": "home", "score": score})
	req := httptest.NewRequest("POST", "/api/games/"+created.ID+"/score", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}
```

- [ ] **Step 2: Run tests — expect failures**

```bash
go test ./internal/api/... -run "TestUpdateScoreAbsolute" -v
```

Expected: `TestUpdateScoreAbsolute` FAIL (score stays 0, not 7); `TestUpdateScoreAbsoluteNegativeRejected` FAIL (gets 200, not 400).

- [ ] **Step 3: Add `Score` field to `UpdateScoreRequest`**

In `internal/api/handler.go`, change `UpdateScoreRequest`:

```go
type UpdateScoreRequest struct {
	Team  string `json:"team"`
	Delta int    `json:"delta"`
	Score *int   `json:"score,omitempty"` // absolute score; if present, overrides delta
}
```

- [ ] **Step 4: Handle absolute score in `updateScore`**

Replace the `switch req.Team` block in the `updateScore` method:

```go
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
```

- [ ] **Step 5: Run all backend tests**

```bash
go test ./internal/api/... -v
```

Expected: all pass.

- [ ] **Step 6: Commit**

```bash
git add internal/api/handler.go internal/api/handler_test.go
git commit -m "feat: support absolute score in score endpoint"
```

---

### Task 2: Frontend types + API client

**Files:**
- Modify: `frontend/src/types/game.ts`
- Modify: `frontend/src/api/client.ts`

- [ ] **Step 1: Add `SetScoreRequest` to types**

In `frontend/src/types/game.ts`, add after the `UpdateScoreRequest` interface:

```typescript
export interface SetScoreRequest {
  team: 'home' | 'away'
  score: number
}
```

- [ ] **Step 2: Add `setScore` to client**

In `frontend/src/api/client.ts`, update the import line at the top:

```typescript
import type { Game, CreateGameRequest, UpdateGameRequest, UpdateScoreRequest, SetScoreRequest } from '../types/game'
```

Add after the existing `updateScore` function:

```typescript
export async function setScore(id: string, request: SetScoreRequest): Promise<Game> {
  const response = await fetch(`${API_BASE}/games/${id}/score`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(request)
  })
  return handleResponse<Game>(response)
}
```

- [ ] **Step 3: Verify TypeScript**

```bash
cd frontend && vue-tsc -b --noEmit
```

Expected: no errors.

- [ ] **Step 4: Commit**

```bash
git add frontend/src/types/game.ts frontend/src/api/client.ts
git commit -m "feat: add setScore API for absolute score sync"
```

---

### Task 3: Rewrite `useGame.ts`

**Files:**
- Modify: `frontend/src/composables/useGame.ts`

This task replaces the file entirely. Score syncs and settings mutations use two independent systems: `syncScore` fires its own fetch; `enqueueSettingsOp` feeds the FIFO settings queue.

- [ ] **Step 1: Replace `useGame.ts`**

```typescript
import { ref, computed, onMounted, onUnmounted } from 'vue'
import type { Game } from '../types/game'
import {
  getGame,
  subscribeToGame,
  setScore as apiSetScore,
  updateGame as apiUpdateGame
} from '../api/client'

interface QueueItem {
  execute: () => Promise<Game>
  rollback: () => void
}

export function useGame(gameId: string, options?: { onError?: (msg: string) => void }) {
  const game = ref<Game | null>(null)
  const loading = ref(true)
  const error = ref<string | null>(null)
  const connected = ref(false)

  // Last scores confirmed by the server
  const serverHomeScore = ref(0)
  const serverAwayScore = ref(0)

  // Whether a score sync fetch is currently in-flight or waiting for network
  const pendingHomeSync = ref(false)
  const pendingAwaySync = ref(false)

  const homeUnsynced = computed(
    () => game.value !== null && game.value.homeTeam.score !== serverHomeScore.value
  )
  const awayUnsynced = computed(
    () => game.value !== null && game.value.awayTeam.score !== serverAwayScore.value
  )

  // Settings queue — plain array to avoid Vue reactifying functions
  const settingsQueue: QueueItem[] = []
  const settingsQueueLength = ref(0)
  const draining = ref(false)
  const queuePaused = ref(false)

  const hasPending = computed(() => settingsQueueLength.value > 0 || draining.value)

  let unsubscribe: (() => void) | null = null

  // Merge server state into local state, preserving optimistic scores when a sync is in-flight
  function mergeServerState(serverGame: Game) {
    if (!game.value) {
      game.value = serverGame
      serverHomeScore.value = serverGame.homeTeam.score
      serverAwayScore.value = serverGame.awayTeam.score
      return
    }
    serverHomeScore.value = serverGame.homeTeam.score
    serverAwayScore.value = serverGame.awayTeam.score
    // Non-score fields always update from server
    game.value.homeTeam.name = serverGame.homeTeam.name
    game.value.homeTeam.color = serverGame.homeTeam.color
    game.value.awayTeam.name = serverGame.awayTeam.name
    game.value.awayTeam.color = serverGame.awayTeam.color
    game.value.currentPeriod = serverGame.currentPeriod
    game.value.status = serverGame.status
    game.value.updatedAt = serverGame.updatedAt
    // Score: only update if no in-flight sync (otherwise keep optimistic value)
    if (!pendingHomeSync.value) game.value.homeTeam.score = serverGame.homeTeam.score
    if (!pendingAwaySync.value) game.value.awayTeam.score = serverGame.awayTeam.score
  }

  async function loadGame() {
    try {
      loading.value = true
      error.value = null
      const g = await getGame(gameId)
      game.value = g
      serverHomeScore.value = g.homeTeam.score
      serverAwayScore.value = g.awayTeam.score
      connected.value = true
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Failed to load game'
      connected.value = false
    } finally {
      loading.value = false
    }
  }

  function subscribe() {
    unsubscribe = subscribeToGame(gameId, (updatedGame) => {
      mergeServerState(updatedGame)
      connected.value = true
    })
  }

  // --- Score sync (independent of settings queue) ---

  async function syncScore(team: 'home' | 'away') {
    if (!navigator.onLine || !game.value) return

    const scoreSent = team === 'home' ? game.value.homeTeam.score : game.value.awayTeam.score

    try {
      const result = await apiSetScore(gameId, { team, score: scoreSent })

      const scoreAfter = team === 'home' ? game.value?.homeTeam.score : game.value?.awayTeam.score
      const userTappedDuring = scoreAfter !== undefined && scoreAfter !== scoreSent

      serverHomeScore.value = result.homeTeam.score
      serverAwayScore.value = result.awayTeam.score

      if (userTappedDuring) {
        // Keep pendingSync true; fire another sync with the new score
        syncScore(team)
      } else {
        if (team === 'home') pendingHomeSync.value = false
        else pendingAwaySync.value = false
        mergeServerState(result)
      }
    } catch (e) {
      if (e instanceof TypeError) {
        // Network error — handleOnline will retry when back online
      } else {
        // Server error — roll back to last confirmed score
        if (game.value) {
          if (team === 'home') {
            game.value.homeTeam.score = serverHomeScore.value
            pendingHomeSync.value = false
          } else {
            game.value.awayTeam.score = serverAwayScore.value
            pendingAwaySync.value = false
          }
        }
        options?.onError?.('Score update failed')
      }
    }
  }

  function updateScoreOptimistic(team: 'home' | 'away', delta: 1 | -1) {
    if (!game.value || game.value.status === 'final') return
    const current = team === 'home' ? game.value.homeTeam.score : game.value.awayTeam.score
    const next = current + delta
    if (next < 0) return

    if (team === 'home') game.value.homeTeam.score = next
    else game.value.awayTeam.score = next

    const alreadyPending = team === 'home' ? pendingHomeSync.value : pendingAwaySync.value
    if (!alreadyPending) {
      if (team === 'home') pendingHomeSync.value = true
      else pendingAwaySync.value = true
      syncScore(team)
    }
    // If already pending: the in-flight or queued sync will detect the new score
    // via the userTappedDuring check and re-fire automatically
  }

  // --- Settings queue ---

  async function drainSettingsQueue() {
    if (draining.value || queuePaused.value || settingsQueue.length === 0) return
    if (!navigator.onLine) return

    draining.value = true
    const item = settingsQueue[0]

    try {
      const result = await item.execute()
      settingsQueue.shift()
      settingsQueueLength.value--
      mergeServerState(result)
      draining.value = false
      drainSettingsQueue()
    } catch (e) {
      draining.value = false
      if (e instanceof TypeError) {
        // Network error — handleOnline will resume
      } else {
        // Server error — roll back and pause
        item.rollback()
        settingsQueue.shift()
        settingsQueueLength.value--
        queuePaused.value = true
        options?.onError?.('Update failed')
      }
    }
  }

  function enqueueSettingsOp(execute: () => Promise<Game>, rollback: () => void) {
    settingsQueue.push({ execute, rollback })
    settingsQueueLength.value++
    if (!navigator.onLine) return
    drainSettingsQueue()
  }

  // --- Public mutations ---

  function incrementScore(team: 'home' | 'away') {
    updateScoreOptimistic(team, 1)
  }

  function decrementScore(team: 'home' | 'away') {
    updateScoreOptimistic(team, -1)
  }

  function updateTeam(team: 'home' | 'away', name: string, color: string) {
    if (!game.value) return
    const prevName = team === 'home' ? game.value.homeTeam.name : game.value.awayTeam.name
    const prevColor = team === 'home' ? game.value.homeTeam.color : game.value.awayTeam.color

    if (team === 'home') { game.value.homeTeam.name = name; game.value.homeTeam.color = color }
    else { game.value.awayTeam.name = name; game.value.awayTeam.color = color }

    const update = team === 'home'
      ? { homeTeam: { name, color, score: game.value.homeTeam.score } }
      : { awayTeam: { name, color, score: game.value.awayTeam.score } }

    enqueueSettingsOp(
      () => apiUpdateGame(gameId, update),
      () => {
        if (!game.value) return
        if (team === 'home') { game.value.homeTeam.name = prevName; game.value.homeTeam.color = prevColor }
        else { game.value.awayTeam.name = prevName; game.value.awayTeam.color = prevColor }
      }
    )
  }

  function advancePeriod() {
    if (!game.value) return
    const prevPeriod = game.value.currentPeriod
    game.value.currentPeriod = prevPeriod + 1
    enqueueSettingsOp(
      () => apiUpdateGame(gameId, { currentPeriod: game.value!.currentPeriod }),
      () => { if (game.value) game.value.currentPeriod = prevPeriod }
    )
  }

  function setPeriod(period: number) {
    if (!game.value || period < 1) return
    const prevPeriod = game.value.currentPeriod
    game.value.currentPeriod = period
    enqueueSettingsOp(
      () => apiUpdateGame(gameId, { currentPeriod: period }),
      () => { if (game.value) game.value.currentPeriod = prevPeriod }
    )
  }

  function finalizeGame() {
    if (!game.value) return
    const prevStatus = game.value.status
    game.value.status = 'final'
    enqueueSettingsOp(
      () => apiUpdateGame(gameId, { status: 'final' }),
      () => { if (game.value) game.value.status = prevStatus }
    )
  }

  function reopenGame() {
    if (!game.value) return
    const prevStatus = game.value.status
    game.value.status = 'active'
    enqueueSettingsOp(
      () => apiUpdateGame(gameId, { status: 'active' }),
      () => { if (game.value) game.value.status = prevStatus }
    )
  }

  function retry() {
    queuePaused.value = false
    drainSettingsQueue()
  }

  async function refresh() {
    await loadGame()
  }

  function handleOnline() {
    if (pendingHomeSync.value) syncScore('home')
    if (pendingAwaySync.value) syncScore('away')
    if (!queuePaused.value) drainSettingsQueue()
  }

  onMounted(() => {
    loadGame()
    subscribe()
    window.addEventListener('online', handleOnline)
  })

  onUnmounted(() => {
    if (unsubscribe) unsubscribe()
    window.removeEventListener('online', handleOnline)
  })

  return {
    game,
    loading,
    error,
    connected,
    hasPending,
    homeUnsynced,
    awayUnsynced,
    queuePaused,
    incrementScore,
    decrementScore,
    updateTeam,
    advancePeriod,
    setPeriod,
    finalizeGame,
    reopenGame,
    retry,
    refresh
  }
}
```

- [ ] **Step 2: Verify TypeScript**

```bash
cd frontend && vue-tsc -b --noEmit
```

Expected: no errors.

- [ ] **Step 3: Commit**

```bash
git add frontend/src/composables/useGame.ts
git commit -m "feat: request queue and idempotent score sync in useGame"
```

---

### Task 4: `TeamScore.vue` — NOT SYNCED badge

**Files:**
- Modify: `frontend/src/components/TeamScore.vue`

- [ ] **Step 1: Add `scoreUnsynced` prop**

In `<script setup>`, update `defineProps`:

```typescript
defineProps<{
  team: Team
  isOwner: boolean
  isFinal: boolean
  showSettings?: boolean
  scoreUnsynced?: boolean
}>()
```

- [ ] **Step 2: Add badge to template**

After the closing `</div>` of `.score-container`, add:

```html
<div v-if="scoreUnsynced" class="unsynced-badge">
  <span class="unsynced-dot"></span>
  NOT SYNCED
</div>
```

- [ ] **Step 3: Add badge CSS**

Add to `<style scoped>`:

```css
.unsynced-badge {
  display: flex;
  align-items: center;
  gap: 0.35rem;
  background: rgba(0, 0, 0, 0.35);
  border-radius: 1rem;
  padding: 0.2rem 0.65rem;
  font-size: 0.7rem;
  font-weight: 600;
  letter-spacing: 0.04em;
  color: rgba(255, 255, 255, 0.9);
  margin-top: 0.5rem;
}

.unsynced-dot {
  width: 0.45rem;
  height: 0.45rem;
  border-radius: 50%;
  background: #FFD700;
  flex-shrink: 0;
}
```

- [ ] **Step 4: Verify TypeScript**

```bash
cd frontend && vue-tsc -b --noEmit
```

Expected: no errors.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/components/TeamScore.vue
git commit -m "feat: add NOT SYNCED badge to TeamScore"
```

---

### Task 5: `SettingsPanel.vue` — disabled prop

**Files:**
- Modify: `frontend/src/components/SettingsPanel.vue`

- [ ] **Step 1: Add `disabled` prop**

In `defineProps`:

```typescript
const props = defineProps<{
  game: Game
  disabled?: boolean
}>()
```

- [ ] **Step 2: Apply `disabled` to all mutation controls**

Add `:disabled="props.disabled"` to every interactive element. The full updated template section by section:

Away team name input:
```html
<input
  v-model="awayName"
  type="text"
  placeholder="Team name"
  maxlength="30"
  :disabled="props.disabled"
  @change="updateAwayTeam"
/>
```

Away color buttons:
```html
<button
  v-for="color in colors"
  :key="color.value"
  class="color-btn"
  :class="{ selected: awayColor === color.value }"
  :style="{ backgroundColor: color.value }"
  :disabled="props.disabled"
  @click="!props.disabled && (awayColor = color.value, updateAwayTeam())"
  :title="color.name"
/>
```

Home team name input:
```html
<input
  v-model="homeName"
  type="text"
  placeholder="Team name"
  maxlength="30"
  :disabled="props.disabled"
  @change="updateHomeTeam"
/>
```

Home color buttons:
```html
<button
  v-for="color in colors"
  :key="color.value"
  class="color-btn"
  :class="{ selected: homeColor === color.value }"
  :style="{ backgroundColor: color.value }"
  :disabled="props.disabled"
  @click="!props.disabled && (homeColor = color.value, updateHomeTeam())"
  :title="color.name"
/>
```

Period select and Next Period button:
```html
<select v-model.number="currentPeriod" :disabled="props.disabled" @change="updatePeriod">
  <option v-for="n in 10" :key="n" :value="n">
    {{ getPeriodLabel(n) }}
  </option>
</select>
<button class="btn secondary" :disabled="props.disabled" @click="$emit('advancePeriod')">
  Next Period
</button>
```

Finalize / Reopen buttons:
```html
<button
  v-if="game.status === 'active'"
  class="btn danger"
  :disabled="props.disabled"
  @click="$emit('finalize')"
>
  Finalize Game
</button>
<button
  v-else
  class="btn secondary"
  :disabled="props.disabled"
  @click="$emit('reopen')"
>
  Reopen Game
</button>
```

- [ ] **Step 3: Add disabled CSS**

Add to `<style scoped>`:

```css
.btn:disabled,
.color-btn:disabled,
input:disabled,
select:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
```

- [ ] **Step 4: Verify TypeScript**

```bash
cd frontend && vue-tsc -b --noEmit
```

Expected: no errors.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/components/SettingsPanel.vue
git commit -m "feat: disable settings panel controls while request is pending"
```

---

### Task 6: `GameView.vue` — wire everything

**Files:**
- Modify: `frontend/src/views/GameView.vue`

- [ ] **Step 1: Update `useGame` call and add toast state**

Replace the existing `useGame` destructuring and add toast state. In `<script setup>`:

```typescript
const toastMessage = ref<string | null>(null)

const {
  game,
  loading,
  error,
  connected,
  hasPending,
  homeUnsynced,
  awayUnsynced,
  queuePaused,
  incrementScore,
  decrementScore,
  updateTeam,
  advancePeriod,
  setPeriod,
  finalizeGame,
  reopenGame,
  retry,
  refresh
} = useGame(gameId.value, {
  onError: (msg: string) => {
    toastMessage.value = msg
    // Score errors: queuePaused stays false — auto-dismiss after 3s
    // Settings queue errors: queuePaused becomes true — toast persists with Retry
    if (!queuePaused.value) {
      setTimeout(() => { toastMessage.value = null }, 3000)
    }
  }
})
```

Remove the old `useGame(gameId.value)` call and the old `const { isOwner: checkOwner } = useOwnership()` block stays unchanged.

- [ ] **Step 2: Update away `TeamScore` in template**

```html
<TeamScore
  :team="game.awayTeam"
  :is-owner="isOwner"
  :is-final="game.status === 'final'"
  :show-settings="true"
  :score-unsynced="awayUnsynced"
  @increment="incrementScore('away')"
  @decrement="decrementScore('away')"
  @open-settings="showSettings = true"
/>
```

- [ ] **Step 3: Update home `TeamScore` in template**

```html
<TeamScore
  :team="game.homeTeam"
  :is-owner="isOwner"
  :is-final="game.status === 'final'"
  :score-unsynced="homeUnsynced"
  @increment="incrementScore('home')"
  @decrement="decrementScore('home')"
/>
```

- [ ] **Step 4: Update status bar — add pending spinner**

Replace the `.status-bar` div:

```html
<div class="status-bar">
  <span v-if="!connected" class="disconnected">Reconnecting...</span>
  <span v-if="hasPending" class="pending-spinner"></span>
  <button class="refresh-btn" @click="refresh" title="Refresh">
    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
      <path d="M23 4v6h-6M1 20v-6h6"/>
      <path d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"/>
    </svg>
  </button>
  <button class="refresh-btn" @click="showQr = true" title="Share QR Code">
    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
      <rect x="2" y="2" width="8" height="8" rx="1"/>
      <rect x="14" y="2" width="8" height="8" rx="1"/>
      <rect x="2" y="14" width="8" height="8" rx="1"/>
      <rect x="14" y="14" width="4" height="4" rx="0.5"/>
      <line x1="22" y1="14" x2="22" y2="18"/>
      <line x1="18" y1="22" x2="22" y2="22"/>
    </svg>
  </button>
  <button class="refresh-btn" @click="showExitConfirm = true" title="New Game">
    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
      <line x1="12" y1="5" x2="12" y2="19"/>
      <line x1="5" y1="12" x2="19" y2="12"/>
    </svg>
  </button>
</div>
```

- [ ] **Step 5: Pass `disabled` to SettingsPanel**

```html
<SettingsPanel
  v-if="showSettings && game"
  :game="game"
  :disabled="hasPending"
  @close="showSettings = false"
  @update-team="updateTeam"
  @set-period="setPeriod"
  @advance-period="advancePeriod"
  @finalize="finalizeGame"
  @reopen="reopenGame"
/>
```

- [ ] **Step 6: Add toast markup**

Add just before the closing `</template>` of the game state block (after the Exit Confirm Overlay div):

```html
<!-- Error toast -->
<div v-if="toastMessage" class="toast">
  <span>{{ toastMessage }}</span>
  <button v-if="queuePaused" class="toast-retry" @click="retry(); toastMessage = null">
    Retry
  </button>
</div>
```

- [ ] **Step 7: Add CSS for spinner and toast**

Add to `<style scoped>`:

```css
.pending-spinner {
  width: 1rem;
  height: 1rem;
  border: 2px solid #ccc;
  border-top-color: #555;
  border-radius: 50%;
  animation: spin 0.7s linear infinite;
  display: inline-block;
  flex-shrink: 0;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

.toast {
  position: fixed;
  bottom: 1.5rem;
  left: 50%;
  transform: translateX(-50%);
  background: #1a1a1a;
  color: white;
  border-radius: 0.5rem;
  padding: 0.6rem 1.2rem;
  font-size: 0.9rem;
  display: flex;
  align-items: center;
  gap: 0.75rem;
  z-index: 2000;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.4);
  white-space: nowrap;
}

.toast-retry {
  background: rgba(255, 255, 255, 0.15);
  border: 1px solid rgba(255, 255, 255, 0.3);
  color: white;
  border-radius: 0.25rem;
  padding: 0.2rem 0.6rem;
  font-size: 0.85rem;
  cursor: pointer;
}

.toast-retry:hover {
  background: rgba(255, 255, 255, 0.25);
}
```

- [ ] **Step 8: Verify TypeScript and build**

```bash
cd frontend && vue-tsc -b --noEmit && npm run build
```

Expected: no errors, build succeeds.

- [ ] **Step 9: Run backend tests**

```bash
go test ./...
```

Expected: all pass.

- [ ] **Step 10: Smoke test**

1. `go build -o scoreboard . && ./scoreboard`
2. Open game as owner in browser
3. **Score taps while online:** tap + rapidly — score updates immediately each tap, no disabled state, no badge
4. **Score sync:** after tapping, score briefly shows NOT SYNCED badge then clears once server confirms
5. **Settings pending:** open Settings, change team name — spinner appears in status bar, settings controls disable until server confirms
6. **Offline score:** DevTools → Network → Offline; tap + several times — local score updates, NOT SYNCED badge appears; restore network — score syncs, badge clears
7. **Offline settings:** while offline, open Settings, change period — spinner appears; restore network — change syncs, spinner clears
8. **Server error toast:** stop the server (`Ctrl-C`), change team name — toast appears with Retry button; restart server, click Retry — change applies

- [ ] **Step 11: Commit**

```bash
git add frontend/src/views/GameView.vue
git commit -m "feat: wire offline feedback — spinner, NOT SYNCED badge, error toast"
```
