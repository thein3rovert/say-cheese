---
id: TASK-1
title: 'Phase 1: Fix SQLite store, query correctness, and thumbnail pipeline'
status: Done
assignee:
  - '@opencode'
created_date: '2026-12-18 00:05'
updated_date: '2026-12-18 00:15'
labels:
  - backend
  - database
  - phase-1
dependencies: []
priority: high
type: bug
ordinal: 1000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Harden the Go SQLite data layer, fix broken/inefficient queries, and fix thumbnail generation and cleanup so photo storage and metadata are reliable before building new features.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SQLite initializes with WAL mode, busy_timeout, foreign_keys ON, and safe connection pooling for modernc.org/sqlite
- [x] #2 Scanning photos from SQLite safely handles NULL values on all nullable text columns without failing
- [x] #3 Fetching a single photo by ID uses a direct SQL WHERE id = ? query instead of loading all photos
- [x] #4 Photo listing, search, and tag queries consistently load photo tags without N+1 queries and use explicit table prefixes
- [x] #5 Thumbnail generation respects EXIF orientation, avoids upscaling small images, writes consistent JPEG thumbnails under photos/thumbs, and runs during startup scanPhotos for newly discovered photos
- [x] #6 Deleting a photo removes both the original image and its thumbnail file from disk, and unused data/thumbs directory creation is removed
- [x] #7 DATA_DIR/paths are injected into handlers instead of repeated os.Getenv calls, failed DB saves clean up uploaded files, and respondJSON does not double-write headers
- [x] #8 Go unit tests cover SQLite store operations (including NULL handling and tags) and thumbnail generation/cleanup
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Configure SQLite pragmas (WAL, busy_timeout, foreign_keys ON, synchronous NORMAL) and single open connection in internal/store/sqlite.go, plus add Close().
2. Update internal/store/photo.go & store.go: NULL-safe scanPhoto for all nullable columns, direct GetPhotoByID, explicit p.* prefixes in GetPhotoByTag, and batch loadTagsForPhotos across ListPhotos/SearchPhotos/GetPhotoByTag with non-nil slices.
3. Update internal/service/photo.go: use GetPhotoByID in GetPhoto and propagate errors in AddTags.
4. Fix internal/service/thumbnail.go: stat before decoding, AutoOrientation(true), no upscaling below 800px, consistent .jpg thumbnail output.
5. Update internal/handler/photo.go, response.go & cmd/server/main.go: inject dataDir into PhotoHandler, close uploaded file before thumbnailing, clean up disk files on SavePhoto failure, delete both photo and thumbnail on DeletePhoto, fix respondJSON buffering, remove unused data/thumbs dir, and generate thumbnails in scanPhotos.
6. Add comprehensive Go unit tests in internal/store, internal/service, and internal/handler and verify with go test -v ./... and go vet ./....
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Validation passed: go test -v -race ./... (11 tests across cmd/server, internal/handler, internal/service, internal/store), go vet ./..., go build ./....
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Hardened SQLite store (WAL, busy_timeout, foreign_keys, single connection pool), made photo scanning NULL-safe across all columns, added direct GetPhotoByID and batch tag loading with explicit table prefixes, fixed thumbnail orientation/no-upscale/JPEG output/cleanup/startup generation, injected dataDir into PhotoHandler, fixed respondJSON buffering, and added Go unit tests. Verified with go test -v -race ./..., go vet ./..., and go build ./....
<!-- SECTION:FINAL_SUMMARY:END -->
