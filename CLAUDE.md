# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Run Commands

### Backend (Go)
```bash
# Run all tests
go test ./...

# Run tests for a specific package
go test ./internal/game/...

# Build the binary (requires frontend build first)
go build -o scoreboard .

# Run the server
./scoreboard
# Or with custom port
PORT=3000 ./scoreboard
```

### Frontend (Vue + TypeScript)
```bash
cd frontend

# Install dependencies
npm install

# Development server (proxies /api to localhost:8080)
npm run dev

# Build for production
npm run build

# Type check
vue-tsc -b
```

### Full Build
```bash
cd frontend && npm run build && cd .. && go build -o scoreboard .
```

## Architecture

### Overview
Real-time sports scoreboard with Go backend serving a Vue SPA. One user "owns" each game (controls score), others subscribe for live updates via SSE.

### Backend Structure (`internal/`)
- **game/**: Core domain - `Game`, `Team`, `GameFormat`, `GameStatus` types and thread-safe `Store`
- **api/**: HTTP handlers for REST endpoints and SSE streaming
- **sse/**: Pub/sub broker for broadcasting game updates to subscribers

### API Endpoints
```
POST   /api/games           - Create game
GET    /api/games/{id}      - Get game state
PATCH  /api/games/{id}      - Update game settings
POST   /api/games/{id}/score - Update score (+1/-1)
GET    /api/games/{id}/events - SSE subscription
```

### Frontend Structure (`frontend/src/`)
- **composables/**: `useGame` (state + SSE), `useOwnership` (localStorage tracking), `useTeams` (saved teams in localStorage)
- **components/**: `TeamScore`, `PeriodDisplay`, `SettingsPanel`
- **views/**: `HomeView` (create game), `GameView` (scoreboard), `NotFoundView`
- **api/client.ts**: REST + SSE client functions
- **types/game.ts**: TypeScript types mirroring Go types

### Key Patterns
- Ownership tracked in localStorage (`scoreboard_owned_games` key)
- Saved teams stored in localStorage (`scoreboard_saved_teams` key); max 5 teams with LRU eviction, shown as selectable chips on game creation
- SSE reconnects automatically; on reconnect, client fetches full state via REST
- Frontend embedded in Go binary via `//go:embed frontend/dist/*`
- SPA routing handled by serving index.html for non-file paths
- QR code sharing: button in game status bar generates a QR code of the game URL via `qrcode` library, displayed in a modal overlay

### Game Formats
Halves, Quarters, Periods (hockey), Innings, Sets, or None. Period display logic in `PeriodDisplay.vue`.
