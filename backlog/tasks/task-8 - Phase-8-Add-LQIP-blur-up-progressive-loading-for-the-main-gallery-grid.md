---
id: TASK-8
title: 'Phase 8: Add LQIP blur-up progressive loading for the main gallery grid'
status: Done
assignee:
  - '@opencode'
created_date: '2026-12-18 00:50'
updated_date: '2026-12-18 00:53'
labels:
  - backend
  - frontend
  - ux
  - performance
  - phase-8
dependencies:
  - TASK-7
priority: medium
type: enhancement
ordinal: 8000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Eliminate abrupt thumbnail pop-in on page refresh by storing tiny inline JPEG blur placeholders (blur_data_url) per photo and crossfading smoothly from blurred placeholder to sharp grid thumbnail across all layouts, with a subtle masonry skeleton while the photo list loads.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Backend stores and exposes blur_data_url (tiny ~24px base64 JPEG LQIP) on upload and startup scanPhotos (with automatic backfill for existing rows)
- [x] #2 Gallery cards across Masonry, Justified, and 3:2 Grid immediately display the blurred placeholder and smoothly crossfade/unblur to the loaded thumbnail with zero layout shift
- [x] #3 Initial gallery fetch displays a clean subtle loading skeleton grid instead of bare text
- [x] #4 Go tests cover blur placeholder generation and backfill; go test -v -race ./..., go vet ./..., and web bun run build pass
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add BlurDataURL (blur_data_url) to model.Photo, SQLite migration, and photo store SELECT/INSERT/UPDATE/scanPhoto.
2. Add GenerateBlurDataURL / GenerateBlurDataURLFromFile in internal/service/thumbnail.go (24px-wide JPEG quality 45, base64 data URI) and return it from GenerateVariants without extra decodes.
3. Wire blur_data_url generation into UploadPhoto and scanPhotos (new files + fast backfill from existing thumbnail or original).
4. Add blur_data_url to web/src/api/types.ts, build a ProgressiveGridImage component in Gallery.tsx that immediately renders the blurred LQIP placeholder and smoothly crossfades/unblurs to the sharp thumbnail on load (handling cached images too), and replace bare Loading... text with a subtle masonry skeleton.
5. Add Go tests, run go test -v -race ./..., go vet ./..., web bun run build, rebuild & restart the :7071 preview server, finalize TASK-8, and commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Validation passed: go test -v -race ./... (25 tests), go vet ./..., go build ./..., and web bun run build. Live preview on :7071 backfilled blur_data_url (~600B JPEG data URIs) and stripped Lightroom "(X of Y)" export counts from captions; mobile grid cards now hide text overlays.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added ~24px JPEG LQIP blur_data_url generation and backfill in backend (model, SQLite schema, GenerateVariants, upload, scanPhotos) and smooth blur-to-sharp progressive loading + pulsing masonry skeleton across all gallery layouts. Also hid grid text overlays on mobile viewports and stripped Lightroom "(X of Y)" export counts from captions in scanPhotos and UI display.
<!-- SECTION:FINAL_SUMMARY:END -->
