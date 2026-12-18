---
id: TASK-5
title: >-
  Phase 5: Upgrade gallery layout, Lightbox navigation, blur-up loading, and
  mobile UX
status: Done
assignee:
  - '@opencode'
created_date: '2026-12-18 00:06'
updated_date: '2026-12-18 00:31'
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
- [x] #1 Lightbox supports next/previous navigation via Left/Right keyboard arrows, on-screen controls, and touch swipe gestures
- [x] #2 Lightbox displays a blurred thumbnail placeholder immediately while the full-resolution image loads and crossfades smoothly on load
- [x] #3 Gallery grid respects photo aspect ratios using stored width/height instead of forcing every photo into a 16:9 crop
- [x] #4 Admin upload supports selecting multiple files and drag-and-drop onto the gallery with per-batch progress and error reporting
- [x] #5 Mobile views provide touch-friendly photo info display and a comfortable responsive EditModal without relying on desktop hover
- [x] #6 GET /api/photos supports pagination (limit/offset or cursor) and the gallery loads additional photos smoothly via load-more or infinite scroll
- [x] #7 Gallery provides a layout switcher allowing live switching between Justified Rows, Masonry Columns, and Uniform 3:2 Grid (persisted in localStorage)
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add optional pagination (limit/offset) to GET /api/photos via ListPhotosPage in store/service/handler (keeping bare GET /api/photos backwards-compatible as JSON array, returning paginated envelope when limit/offset are supplied) + Go tests.
2. Update web/src/api/photos.ts with useInfinitePhotos (TanStack useInfiniteQuery) and batch upload helper supporting multi-file progress & error reporting.
3. Upgrade web/src/components/Lightbox.tsx: prev/next navigation (ArrowLeft/ArrowRight keys, on-screen buttons, mobile touch swipe), blurred thumbnail placeholder crossfading to full-res image on load, neighbor preloading, and touch-friendly info panel toggle.
4. Upgrade web/src/components/Gallery.tsx: live layout switcher persisted in localStorage (Justified Rows, Masonry Columns, Uniform 3:2 Grid) using stored photo width/height, infinite scroll IntersectionObserver + Load More fallback, admin drag-and-drop multi-file upload overlay with progress banner, and mobile-friendly card captions.
5. Polish web/src/App.tsx (multi-file upload input + shared batch progress banner) and web/src/components/EditModal.tsx (responsive mobile bottom-sheet layout with sticky header/footer and single/two-column breakpoints).
6. Verify with go test -v -race ./..., go vet ./..., and web bun run build.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Validation passed: go test -v -race ./... (24 tests including TestListPhotosPagination), go vet ./..., go build ./..., and web bun run build (tsc + vite).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added optional limit/offset pagination to GET /api/photos with infinite scroll + load-more fallback, added live persisted layout switcher (Justified Rows, Masonry Columns, Uniform 3:2 Grid) respecting photo aspect ratios, upgraded Lightbox with arrow/button/swipe navigation, neighbor preloading, blurred thumbnail crossfade, and touch-friendly info toggle, added multi-file & drag-and-drop batch upload with progress/error banner, and made EditModal a responsive mobile bottom-sheet with sticky header/footer. Verified with go test -v -race ./..., go vet ./..., and bun run build.
<!-- SECTION:FINAL_SUMMARY:END -->
