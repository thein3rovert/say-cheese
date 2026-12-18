---
id: TASK-1
title: 'Phase 1: Fix SQLite store, query correctness, and thumbnail pipeline'
status: To Do
assignee: []
created_date: '2026-12-18 00:05'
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
- [ ] #1 SQLite initializes with WAL mode, busy_timeout, foreign_keys ON, and safe connection pooling for modernc.org/sqlite
- [ ] #2 Scanning photos from SQLite safely handles NULL values on all nullable text columns without failing
- [ ] #3 Fetching a single photo by ID uses a direct SQL WHERE id = ? query instead of loading all photos
- [ ] #4 Photo listing, search, and tag queries consistently load photo tags without N+1 queries and use explicit table prefixes
- [ ] #5 Thumbnail generation respects EXIF orientation, avoids upscaling small images, writes consistent JPEG thumbnails under photos/thumbs, and runs during startup scanPhotos for newly discovered photos
- [ ] #6 Deleting a photo removes both the original image and its thumbnail file from disk, and unused data/thumbs directory creation is removed
- [ ] #7 DATA_DIR/paths are injected into handlers instead of repeated os.Getenv calls, failed DB saves clean up uploaded files, and respondJSON does not double-write headers
- [ ] #8 Go unit tests cover SQLite store operations (including NULL handling and tags) and thumbnail generation/cleanup
<!-- AC:END -->
