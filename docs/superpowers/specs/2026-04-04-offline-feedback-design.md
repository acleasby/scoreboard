# Offline & Pending Feedback Design

**Date:** 2026-04-04
**Status:** Approved

## Problem

When the network is down or a score update request fails, the UI gives no feedback:
- Tapping +/- shows no indication the button was pressed
- There is no visual sign that a request is in-flight or queued
- Failed requests are silently swallowed (console.error only)
- There is no way to make changes while offline and have them sync when reconnected

## Design

### Score Updates — Idempotent, Always Interactive

Score changes are applied immediately to the UI on button tap. Score buttons are **never disabled** — the user can always tap +/-.

Score updates do not queue as deltas. Instead, a single "sync score" operation is maintained per team. When a tap happens, either a new sync is enqueued or the already-queued sync's target is updated to the current local score. When executed, the sync sends the **absolute current score** to the server.

This requires a backend change: the score endpoint must accept an absolute target score in addition to (or instead of) +1/-1 delta.

**"Not synced" indicator:** A small pill badge — `● NOT SYNCED` — appears below the score number in `TeamScore` when the local score differs from the last server-confirmed score. It disappears once the server confirms the value. `TeamScore` receives a `scoreUnsynced: boolean` prop to control this.

### Settings Updates — Queued and Blocking

All non-score mutations (`updateTeam`, `advancePeriod`, `setPeriod`, `finalizeGame`, `reopenGame`) go through a FIFO request queue. The settings panel is disabled while any operation is pending.

### Request Queue (`useGame.ts`)

An in-memory queue of operations. Each entry: `{ execute: () => Promise<Game>, rollback: () => void }`. State: `queue` array, `draining` boolean, `queuePaused` boolean.

**On any settings mutation:**
1. If `!navigator.onLine` → apply optimistic change, enqueue, return (no fetch)
2. Apply optimistic change to local state
3. Push `{ execute, rollback }` to queue
4. If not draining and not paused → start draining

**Drain loop:**
1. Set `draining = true`, take `queue[0]`
2. **Success:** remove from queue, continue with next item; if queue empty, `draining = false`
3. **Network/offline failure:** `draining = false`, wait for `online` event to resume
4. **Server error:** call `queue[0].rollback()`, remove from queue, `draining = false`, `queuePaused = true`, call `onError('Update failed')`

**`window online` event:** if `queue.length > 0` and not paused → resume draining.

**`hasPending` computed:** `queue.length > 0 || draining`

### Offline Detection

`navigator.onLine` is checked before each fetch. `window` `online`/`offline` events are wired in `onMounted`/`onUnmounted` alongside the existing SSE subscription.

The existing `connected` ref (SSE state) is unchanged.

### Pending Indicator

A small spinner in the **center status bar** (`GameView`) is visible when `hasPending`. This covers all queued settings operations. Score updates have their own per-team "NOT SYNCED" badge and do not contribute to `hasPending`.

### Settings Panel

`SettingsPanel` receives a `disabled: boolean` prop. All action buttons are disabled when `hasPending`.

### Error Toast (`GameView.vue`)

Inline toast — no separate composable.

- `toastMessage: string | null` ref in `GameView`
- `showToast(msg)` sets `toastMessage`; toast auto-dismisses after 3s **unless** `queuePaused` is true, in which case a **Retry** button is shown and the toast persists until dismissed
- `retry()` function exported from `useGame`: sets `queuePaused = false`, resumes draining
- Toast renders as a fixed dark pill: `position: fixed; bottom: 1.5rem; left: 50%; transform: translateX(-50%)`
- Sits above all overlays (high `z-index`)

`useGame` accepts `onError: (msg: string) => void` and `onRetryAvailable: () => void` callbacks (or a single callback with a retry flag).

## Files Changed

| File | Change |
|------|--------|
| `internal/api/` (backend) | Score endpoint accepts absolute target score |
| `frontend/src/composables/useGame.ts` | Request queue, idempotent score sync, `hasPending`, offline detection, `onError`/retry callbacks, `online`/`offline` event listeners |
| `frontend/src/components/TeamScore.vue` | Add `scoreUnsynced` prop and "NOT SYNCED" badge |
| `frontend/src/views/GameView.vue` | Spinner in status bar, toast with optional Retry, wire callbacks |
| `frontend/src/components/SettingsPanel.vue` | Add `disabled` prop, disable all action buttons when true |

## Out of Scope

- Persisting the queue across page reloads (in-memory only)
- Queuing score updates as deltas (score sync is always absolute)
- Changes to the SSE reconnect logic
- Request serialization beyond the existing FIFO queue
