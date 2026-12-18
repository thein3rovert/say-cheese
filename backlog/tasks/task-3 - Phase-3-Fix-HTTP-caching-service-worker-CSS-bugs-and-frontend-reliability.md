---
id: TASK-3
title: 'Phase 3: Fix HTTP caching, service worker, CSS bugs, and frontend reliability'
status: To Do
assignee: []
created_date: '2026-12-18 00:06'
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
- [ ] #1 Static /photos/ responses use long-lived immutable cache headers instead of no-cache/no-store
- [ ] #2 Service worker uses network-first for HTML/navigation requests so deployments never strand users on stale bundles, and manifest.json does not lock orientation to portrait
- [ ] #3 EditModal uses valid design tokens (--color-black-raised instead of missing --color-black-elevated), tokens.css does not duplicate @import tailwindcss, and App root uses w-full instead of w-screen
- [ ] #4 Lightbox displays photo.description when present
- [ ] #5 Gallery search input is debounced so typing does not fire an API request on every keystroke
- [ ] #6 Gallery, Lightbox, EditModal, and Upload display clear error and pending feedback instead of failing silently, and delete uses an in-app confirmation instead of window.confirm
- [ ] #7 Header RSS button serves a working /rss.xml photo feed and Menu button is wired to a useful menu/nav drawer or removed if unused
<!-- AC:END -->
