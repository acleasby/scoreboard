# Scoreboard Application Design

## Overview

A real-time sports scoreboard application allowing users to create game sessions, track scores, and share live updates with observers. One user "owns" each game and controls the score; others subscribe for live updates via a shareable URL.

## Design Decisions

| Decision | Choice |
|----------|--------|
| Ownership model | Browser session-based (localStorage) |
| Game formats | Fixed presets (Halves, Quarters, Periods, Innings, Sets, None) |
| Score updates | Explicit +/- buttons (owner only) |
| Settings scope | Team names, colors, format, period control, finalize/reopen |
| Finalization | Lock with owner undo capability |

## Architecture

```
┌─────────────────┐         ┌─────────────────────────────┐
│   Vue.js SPA    │◄──SSE───│        Go Server            │
│   (TypeScript)  │───HTTP──►│                             │
└─────────────────┘         │  ┌─────────────────────────┐│
                            │  │   Game Engine           ││
                            │  │   - In-memory store     ││
                            │  │   - SSE broadcaster     ││
                            │  └─────────────────────────┘│
                            │  ┌─────────────────────────┐│
                            │  │   Static File Server    ││
                            │  │   - Serves Vue app      ││
                            │  └─────────────────────────┘│
                            └─────────────────────────────┘
```

- **Go Server**: Single binary serving REST API + static Vue frontend
- **Vue SPA**: TypeScript-based UI with SSE for live updates
- **Storage**: In-memory (persists until server restart per requirements)

## Data Model

### Server (Go)

```go
type Game struct {
    ID            string       // 6-char alphanumeric (e.g., "abc123")
    HomeTeam      Team
    AwayTeam      Team
    Format        GameFormat   // "halves"|"quarters"|"periods"|"innings"|"sets"|"none"
    CurrentPeriod int          // 1, 2, 3... (0 if format is "none")
    Status        GameStatus   // "active"|"final"
    CreatedAt     time.Time
}

type Team struct {
    Name  string   // Max 30 chars
    Color string   // Hex color (e.g., "#E63946")
    Score int      // Current total score (>= 0)
}
```

### Client (localStorage)

```typescript
// Key: "scoreboard_owned_games"
// Value: string[] of game IDs created by this browser
["abc123", "xyz789"]
```

### Period Display Logic

| Format | Display |
|--------|---------|
| Halves | "1st Half", "2nd Half" |
| Quarters | "1st Qtr", "2nd Qtr", "3rd Qtr", "4th Qtr" |
| Periods | "1st Period", "2nd Period", "3rd Period" |
| Innings | "1st", "2nd", "3rd"... |
| Sets | "Set 1", "Set 2"... |
| None | (not displayed) |

## API Endpoints

### REST

```
POST   /api/games
       Create new game
       Request:  { homeTeam: {name, color}, awayTeam: {name, color}, format }
       Response: { id, homeTeam, awayTeam, format, currentPeriod, status, createdAt }

GET    /api/games/:id
       Get current game state
       Response: { id, homeTeam, awayTeam, format, currentPeriod, status, createdAt }

PATCH  /api/games/:id
       Update game settings (owner actions)
       Request:  { homeTeam?, awayTeam?, currentPeriod?, status? }
       Response: { ...fullGameState }

POST   /api/games/:id/score
       Update score
       Request:  { team: "home"|"away", delta: 1|-1 }
       Response: { ...fullGameState }
```

### Server-Sent Events

```
GET    /api/games/:id/events
       Subscribe to game updates

       Event types:
       - "update": Full game state on any change
       - "ping": Keep-alive every 30 seconds
```

## Frontend Structure

```
src/
├── App.vue                 # Router outlet
├── views/
│   ├── HomeView.vue        # Landing page - "Create Game" button
│   ├── GameView.vue        # Main scoreboard display
│   └── NotFoundView.vue    # Invalid game ID
├── components/
│   ├── TeamScore.vue       # Team name, score, +/- buttons (if owner)
│   ├── SettingsPanel.vue   # Slide-out panel for game config
│   └── PeriodDisplay.vue   # Shows "2nd Quarter", etc.
├── composables/
│   ├── useGame.ts          # Game state + SSE subscription
│   └── useOwnership.ts     # localStorage ownership check
└── api/
    └── client.ts           # REST API calls
```

## UI Layout

```
┌─────────────────────────┐
│  Away Team    [⚙️]      │  ← Team color background, settings icon (owner only)
│       0                 │  ← Large score + optional +/- buttons
│    [2nd Qtr]            │  ← Period indicator
├─────────────────────────┤
│     [🔄]                │  ← Refresh/reconnect button
├─────────────────────────┤
│  Home Team              │  ← Team color background
│       0                 │  ← Large score + optional +/- buttons
└─────────────────────────┘
```

### Settings Panel (Owner Only)

```
┌─────────────────────────────┐
│  Game Settings         [X] │
├─────────────────────────────┤
│  Away Team                  │
│  [Name input__________]     │
│  Color: [■ Blue ▼]          │
│                             │
│  Home Team                  │
│  [Name input__________]     │
│  Color: [■ Red  ▼]          │
│                             │
│  Format: [Quarters ▼]       │
│                             │
│  Period: [2nd Qtr ▼]        │
│          [Next Period]      │
│                             │
├─────────────────────────────┤
│  [Finalize Game]            │
│  [Reopen Game]              │  ← Only when finalized
└─────────────────────────────┘
```

### Color Presets

8 common team colors: Red, Blue, Green, Gold, Purple, Orange, Black, White

## Error Handling

| Scenario | Behavior |
|----------|----------|
| SSE disconnect | Show "Reconnecting..." indicator; auto-reconnect |
| On reconnect | Fetch full state via REST to ensure sync |
| Game not found | Show error page with link to create new game |
| Game finalized | Hide +/- buttons, show "Final" badge |
| Clear localStorage | User loses ownership (acceptable trade-off) |
| Score at 0 | Decrement ignored |
| Server restart | All games lost; clients see "Game not found" |

## Input Validation

- Team names: Max 30 characters, trimmed whitespace
- Score: Cannot go below 0
- Period: Cannot go below 1; no upper limit (overtime support)
- Game ID: 6-char alphanumeric (~56 billion combinations)
