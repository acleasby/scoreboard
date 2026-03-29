# Favicon Design Spec

**Date:** 2026-03-29

## Summary

Replace the default Vite favicon with a custom sports-themed favicon featuring a segmented LED-style "S" on a dark background. Also fix the page title from "frontend" to "Scoreboard".

## Visual Design

- **Shape:** Rounded square (80×80 viewBox, rx=12)
- **Background:** Near-black (`#111`)
- **Letter:** Capital "S" rendered as a 7-segment scoreboard display
- **Segment color:** Amber/orange (`#F4A261`) — references classic LED scoreboard aesthetics
- **Segment geometry:**
  - Top horizontal: `x=22 y=14 w=36 h=7 rx=3`
  - Top-left vertical: `x=14 y=18 w=7 h=22 rx=3`
  - Middle horizontal: `x=22 y=36 w=36 h=7 rx=3`
  - Bottom-right vertical: `x=59 y=43 w=7 h=22 rx=3`
  - Bottom horizontal: `x=22 y=59 w=36 h=7 rx=3`

## File Format

SVG only. No PNG or ICO fallbacks needed — the app targets modern browsers on shared devices.

## Changes

| File | Change |
|------|--------|
| `frontend/public/vite.svg` | Replace content with new favicon SVG (keep filename as `favicon.svg`) |
| `frontend/index.html` | Update `<link rel="icon">` href from `/vite.svg` to `/favicon.svg`; update `<title>` from `frontend` to `Scoreboard` |

> Note: the old `vite.svg` file should be deleted and a new `favicon.svg` created, since the filename changes.

## Out of Scope

- Apple touch icon / PWA manifest icons
- Dark mode favicon variant
- Animated favicon
