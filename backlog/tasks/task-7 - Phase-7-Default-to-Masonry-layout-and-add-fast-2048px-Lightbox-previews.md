---
id: TASK-7
title: 'Phase 7: Default to Masonry layout and add fast 2048px Lightbox previews'
status: Done
assignee:
  - '@opencode'
created_date: '2026-12-18 00:38'
updated_date: '2026-12-18 00:41'
labels:
  - backend
  - frontend
  - performance
  - ux
  - phase-7
dependencies:
  - TASK-6
priority: high
type: enhancement
ordinal: 7000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Make Masonry the default gallery layout and add a 2048px Lightbox preview tier (photos/previews/) so viewing 5-11MB camera originals over Tailscale or mobile loads rapidly while keeping the original file downloadable.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Gallery defaults to Masonry layout (with switcher still available or defaulting cleanly to masonry)
- [x] #2 Backend generates 2048px JPEG previews under photos/previews/ on upload and startup scanPhotos (with backfill for existing rows and cleanup on delete)
- [x] #3 Photo model and API expose preview_path and Lightbox renders preview_path (falling back to path) with a Download Original button linking to the untouched full-res original
- [x] #4 Lightbox only preloads adjacent previews after the current image finishes loading so it never starves bandwidth
- [x] #5 Go tests cover preview generation, backfill, and delete cleanup; go test -v -race ./..., go vet ./..., and web bun run build pass
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add PreviewPath (preview_path) to model.Photo, SQLite migration, and photo store SELECT/INSERT/UPDATE/scanPhoto.
2. Extend internal/service/thumbnail.go with GeneratePreview (max 2048px longest edge, JPEG quality 85, AutoOrientation, no upscaling) writing to photos/previews/ alongside GenerateThumbnail, and reuse shared variant helper so both are clean and DRY.
3. Wire preview generation into UploadPhoto, scanPhotos (new files + backfill for existing rows), and cleanup in DeletePhoto and orphan removal in scanPhotos.
4. Update frontend: add preview_path to Photo type, default Gallery layout to masonry, render preview_path || path in Lightbox with blurred thumbnail crossfade, delay neighbor preview preloading until current image finishes loading, and add a Download Original button in Lightbox toolbar.
5. Update Dockerfile to pre-create /app/data/photos/previews, add Go tests, verify with go test -v -race ./..., go vet ./..., web bun run build, and restart the :7071 Tailscale preview server.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Validation passed: go test -v -race ./... (25 tests including TestGenerateVariantsCreatesThumbnailAndPreview, updated DeletePhoto and scanPhotos tests), go vet ./..., go build ./..., and web bun run build. Live preview on :7071 automatically backfilled all 10 Boxhill photos into photos/previews/ (207KB-705KB vs 2.5MB-11MB originals, ~15x smaller).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Switched default gallery layout to Masonry and added a 2048px JPEG Lightbox preview tier (photos/previews/) generated alongside 800px thumbnails in a single decode on upload and startup scan (with backfill and delete/orphan cleanup). Lightbox now loads preview_path (~200-700KB instead of 5-11MB originals), defers neighbor preloading until the current image finishes loading, and includes a Download Original button in the toolbar. Verified with go test -v -race ./..., go vet ./..., web bun run build, and live Tailscale preview on :7071.
<!-- SECTION:FINAL_SUMMARY:END -->
