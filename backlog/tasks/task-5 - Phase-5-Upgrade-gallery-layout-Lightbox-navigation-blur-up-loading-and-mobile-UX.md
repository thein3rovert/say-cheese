---
id: TASK-5
title: >-
  Phase 5: Upgrade gallery layout, Lightbox navigation, blur-up loading, and
  mobile UX
status: To Do
assignee: []
created_date: '2026-12-18 00:06'
updated_date: '2026-12-18 00:12'
labels:
  - frontend
  - backend
  - ux
  - mobile
  - phase-5
dependencies:
  - TASK-4
priority: medium
type: feature
ordinal: 5000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Elevate the photography viewing and uploading experience with aspect-ratio-aware grid layout, Lightbox navigation and blur-up previews, multi-file drag-and-drop upload, pagination, and mobile ergonomics.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Lightbox supports next/previous navigation via Left/Right keyboard arrows, on-screen controls, and touch swipe gestures
- [ ] #2 Lightbox displays a blurred thumbnail placeholder immediately while the full-resolution image loads and crossfades smoothly on load
- [ ] #3 Gallery grid respects photo aspect ratios using stored width/height instead of forcing every photo into a 16:9 crop
- [ ] #4 Admin upload supports selecting multiple files and drag-and-drop onto the gallery with per-batch progress and error reporting
- [ ] #5 Mobile views provide touch-friendly photo info display and a comfortable responsive EditModal without relying on desktop hover
- [ ] #6 GET /api/photos supports pagination (limit/offset or cursor) and the gallery loads additional photos smoothly via load-more or infinite scroll
- [ ] #7 Gallery provides a layout switcher allowing live switching between Justified Rows, Masonry Columns, and Uniform 3:2 Grid (persisted in localStorage)
<!-- AC:END -->
