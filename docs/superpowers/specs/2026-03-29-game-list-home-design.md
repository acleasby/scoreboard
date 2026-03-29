# Design: Game List on Home Screen

**Date:** 2026-03-29

## Overview

Add a list of recent games below the Create Game button on the home screen. Users can click a game to navigate directly to its scoreboard without creating a new one. Up to 10 games are shown, sorted by most recently updated descending, including both active and final games.

## Backend Changes

### `internal/game/types.go`
- Add `UpdatedAt time.Time` field to the `Game` struct (JSON: `"updatedAt"`)
- Set `UpdatedAt = time.Now()` in `NewGame()`

### `internal/game/store.go`
- Set `game.UpdatedAt = time.Now()` in `Store.Update()` before storing
- Add `Store.List(limit int) []Game` method: collect all games, sort by `UpdatedAt` descending, return the first `limit` entries as copies

### `internal/api/handler.go`
- Add `listGames` handler for `GET /api/games`
- Calls `h.store.List(10)`, returns JSON array (200)
- Register route in `RegisterRoutes`

## Frontend Changes

### `frontend/src/types/game.ts`
- Add `updatedAt: string` to the `Game` interface

### `frontend/src/api/client.ts`
- Add `listGames(): Promise<Game[]>` — `GET /api/games`

### `frontend/src/views/HomeView.vue`
- On `onMounted`, call `listGames()` and store result in `recentGames: Ref<Game[]>` (empty array default; errors silently ignored — list is best-effort)
- Below the Create Game button, render a divider and the game list when `recentGames.length > 0`
- Each row (compact, single line):
  - Left: away team color dot · "Away vs Home" team names
  - Right: score ("21 – 14") · period+format label · Live/Final badge
- Period label logic: inline helper function `periodLabel(game: Game): string` mirroring the switch logic in `PeriodDisplay.vue`; returns empty string when `format === 'none'`
- Format display: capitalize the raw format value (e.g. `"quarters"` → `"Quarters"`); omitted when `format === 'none'`
- For `format === 'none'`: show only the score and the Live/Final badge — no period or format text
- Status badge: "Live" in green (`#2A9D8F`) for active, "Final" in gray for final
- Clicking a row: `router.push('/game/' + game.id)`

## Layout

```
[ Create Game button ]

─────── or join an ongoing game ────────

[ ● Hawks vs Eagles    21 – 14   3rd Qtr · Quarters   LIVE  ]
[ ● Lions vs Bears      3 – 1    2nd Half · Halves    FINAL ]
[ ● Tigers vs Wolves    7 – 7    2nd Period · Periods  LIVE  ]
...up to 10 rows
```

## What's Not in Scope

- Live refresh of the game list (one-time fetch on mount)
- Filtering by ownership or status
- Pagination beyond 10 entries
