# Offline & Pending Feedback Design

**Date:** 2026-04-04
**Status:** Approved

## Problem

When the network is down or a score update request fails, the UI gives no feedback:
- Tapping +/- shows no indication the button was pressed
- There is no visual sign that a request is in-flight
- Failed requests are silently swallowed (console.error only)

## Design

### Optimistic Updates

Score changes are applied immediately to the UI on button tap. If the server request fails, the score rolls back to its pre-tap value.

### Offline Detection

Before firing a fetch, `navigator.onLine` is checked. If the browser reports offline, the fetch is skipped entirely and the error toast is shown immediately — no waiting for a request timeout. The `window` `online`/`offline` events are wired up alongside the existing SSE subscription in `useGame`.

The existing `connected` ref (tracks SSE state) is unchanged.

### Pending State (`useGame.ts`)

Two new boolean refs: `homePending` and `awayPending`.

`incrementScore` / `decrementScore` flow:
1. If `!navigator.onLine` → call `onError('Score update failed')`, return
2. Apply optimistic delta to `game.value`
3. Set `pending = true` for the affected team
4. Await the API call
5. **Success:** server response updates `game.value`, clear pending
6. **Failure:** roll back score (subtract the delta), clear pending, call `onError('Score update failed')`

`useGame` accepts an optional `onError: (msg: string) => void` callback parameter, called on failure.

### Pending UI (`TeamScore.vue`)

New prop: `pending: boolean`

When `pending` is true:
- +/- buttons are `disabled` with reduced opacity
- A small CSS spinner (~1.2rem) appears centered below the score number
- Score display and layout dimensions are unchanged

### Error Toast (`GameView.vue`)

Inline toast — no separate composable.

- `toastMessage: string | null` ref in `GameView`
- `showToast(msg)`: sets `toastMessage`, schedules `setTimeout` (3s) to clear it
- Passed as `onError` callback to `useGame`
- Renders as a fixed dark pill: `position: fixed; bottom: 1.5rem; left: 50%; transform: translateX(-50%)`
- Visible only when `toastMessage` is non-null
- Sits above all overlays (high `z-index`)

## Files Changed

| File | Change |
|------|--------|
| `frontend/src/composables/useGame.ts` | Add `homePending`/`awayPending` refs, optimistic update logic, offline check, `onError` callback param, `online`/`offline` event listeners |
| `frontend/src/components/TeamScore.vue` | Add `pending` prop, spinner element, disabled button state |
| `frontend/src/views/GameView.vue` | Add `toastMessage` ref, `showToast` function, toast markup and CSS, wire `onError` |

## Out of Scope

- Request serialization / queue for rapid taps (not needed; SSE re-syncs on reconnect)
- Retry affordance on the toast
- Changes to `SettingsPanel` actions (period advance, team rename, finalize)
