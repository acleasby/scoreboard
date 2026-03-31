# Game Pruning Design

**Date:** 2026-03-31
**Status:** Approved

## Problem

Games accumulate in the in-memory store indefinitely. Games that have not been updated for 10 days are stale and should be removed.

## Requirements

- Games are removed when they have not been updated for 10 days (based on `UpdatedAt`).
- Pruning is triggered by the game list request (`GET /api/games`).
- A game created but never updated is considered stale once 10 days have elapsed since creation (because `UpdatedAt == CreatedAt` at creation time).

## Design

### Constant

Add a package-level constant in `internal/game/store.go`:

```go
const StaleGameAge = 10 * 24 * time.Hour
```

### `Prune(maxAge time.Duration)` on `Store`

```go
func (s *Store) Prune(maxAge time.Duration) {
    s.mu.Lock()
    defer s.mu.Unlock()
    for id, g := range s.games {
        if time.Since(g.UpdatedAt) > maxAge {
            delete(s.games, id)
        }
    }
}
```

### `List()` calls `Prune` first

```go
func (s *Store) List(limit int) []Game {
    s.Prune(StaleGameAge)
    s.mu.RLock()
    // ... existing logic unchanged
}
```

The write lock in `Prune` and the read lock in `List` are acquired sequentially (not nested), which is safe.

## Out of Scope

- Pruning on individual `GET /api/games/{id}` — stale games remain directly accessible until the list is requested.
- Background/scheduled pruning — not needed; on-demand is sufficient.
- Configurable threshold — 10 days is hardcoded as a named constant.

## Testing

In `store_test.go`:

1. **Stale games are pruned:** Create a game, set its `UpdatedAt` to 11 days ago via direct field access on the internal map, call `List()`, assert the game is absent.
2. **Fresh games survive:** Create a game with a recent `UpdatedAt`, call `List()`, assert it is present.
3. **Mixed:** Create one stale and one fresh game, call `List()`, assert only the fresh game is returned.

Tests access `store.games` directly (same package) to backdate `UpdatedAt` without needing a test helper or exported setter.
