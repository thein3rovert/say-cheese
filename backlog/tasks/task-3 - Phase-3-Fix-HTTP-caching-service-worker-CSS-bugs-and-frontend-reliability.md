---
id: TASK-3
title: 'Phase 3: Fix HTTP caching, service worker, CSS bugs, and frontend reliability'
status: Done
assignee:
  - '@opencode'
created_date: '2026-12-18 00:06'
updated_date: '2026-12-18 00:21'
labels:
  - frontend
  - backend
  - pwa
  - phase-3
dependencies:
  - TASK-2
priority: high
type: bug
ordinal: 3000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Fix performance-killing photo no-cache headers, eliminate the stale-HTML service worker trap, repair broken CSS tokens and layout bugs, add proper frontend error/loading feedback, and wire or remove dead header buttons.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Static /photos/ responses use long-lived immutable cache headers instead of no-cache/no-store
- [x] #2 Service worker uses network-first for HTML/navigation requests so deployments never strand users on stale bundles, and manifest.json does not lock orientation to portrait
- [x] #3 EditModal uses valid design tokens (--color-black-raised instead of missing --color-black-elevated), tokens.css does not duplicate @import tailwindcss, and App root uses w-full instead of w-screen
- [x] #4 Lightbox displays photo.description when present
- [x] #5 Gallery search input is debounced so typing does not fire an API request on every keystroke
- [x] #6 Gallery, Lightbox, EditModal, and Upload display clear error and pending feedback instead of failing silently, and delete uses an in-app confirmation instead of window.confirm
- [x] #7 Header RSS button serves a working /rss.xml photo feed and Menu button is wired to a useful menu/nav drawer or removed if unused
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Update /photos/ static handler in cmd/server/main.go to serve Cache-Control: public, max-age=31536000, immutable, and add GET /rss.xml endpoint in internal/handler/rss.go (+ Go tests for cache headers and RSS XML).
2. Fix web/public/sw.js (bump cache version, network-first for navigation/HTML, skip /api/ and non-GET requests, skipWaiting + clients.claim) and remove portrait orientation lock in web/public/manifest.json.
3. Fix CSS & layout bugs: remove duplicate @import "tailwindcss" from web/src/tokens.css, replace missing --color-black-elevated with --color-black-raised in EditModal.tsx, and replace w-screen with w-full in App.tsx.
4. Wire header buttons in App.tsx: RSS links to /rss.xml, Menu opens a working dropdown menu (Gallery/Admin switcher, RSS feed), and upload displays clear pending spinner and error/success feedback.
5. Improve Gallery.tsx, Lightbox.tsx, and EditModal.tsx: debounce search (250ms), display photo.description in Lightbox, add error/loading states for queries and mutations, and replace window.confirm delete with an inline in-app confirmation UI.
6. Verify with go test -v -race ./..., go vet ./..., and web bun run build.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Validation passed: go test -v -race ./... (18 tests including immutable /photos/ Cache-Control and /rss.xml XML output), go vet ./..., and web bun run build (tsc + vite).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Switched /photos/ to immutable 1-year Cache-Control, fixed sw.js to use network-first navigation caching and unlocked manifest.json orientation, fixed CSS token (--color-black-raised), duplicate Tailwind import, and w-screen overflow, added Lightbox description + in-app delete confirmation, debounced Gallery search with query/mutation error UI, and wired /rss.xml feed and interactive header menu. Verified with go test -v -race ./..., go vet ./..., and bun run build.
<!-- SECTION:FINAL_SUMMARY:END -->
