---
id: TASK-4
title: 'Phase 4: Auto-extract EXIF/IPTC/XMP metadata, finish tags, and add cheese CLI'
status: Done
assignee:
  - '@opencode'
created_date: '2026-12-18 00:06'
updated_date: '2026-12-18 00:27'
labels:
  - backend
  - frontend
  - exif
  - tags
  - phase-4
dependencies:
  - TASK-3
priority: medium
type: feature
ordinal: 4000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Automatically extract EXIF/IPTC/XMP metadata and image dimensions on upload and startup scan, complete end-to-end tag management across API and UI, and provide a lightweight cmd/cheese CLI for batch uploading and updating photo metadata without opening the UI.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Uploading or scanning a photo automatically extracts EXIF fields (camera, lens, aperture, shutter speed, ISO, date taken) and image width/height when available while allowing manual overrides
- [x] #2 Existing photos in the database can have width/height and missing EXIF backfilled safely via migration/startup or CLI tool
- [x] #3 GET /api/tags returns all tags and PUT /api/photos/{id} supports updating a photo tags list atomically
- [x] #4 UploadPhoto returns the created photo including its attached tags
- [x] #5 EditModal allows adding and removing tags on a photo with autocomplete from existing tags
- [x] #6 Clicking a tag pill in Gallery or Lightbox filters the gallery by that tag with a visible active-filter chip to clear it
- [x] #7 Go tests cover EXIF/dimension extraction and tag CRUD/update flows
- [x] #8 Embedded IPTC/XMP metadata (title/caption, description, keywords/tags, location) is extracted when present alongside EXIF
- [x] #9 A lightweight cmd/cheese CLI supports upload (single or batch with --location, --tags, --caption), list, update, and delete via Bearer token auth
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add width and height columns to model.Photo and SQLite schema migration (plus backfill of missing width/height and empty EXIF on startup scanPhotos for existing rows).
2. Implement internal/service/metadata.go using pure-Go metadata extraction (EXIF camera/lens/aperture/shutter/ISO/date_taken, IPTC/XMP title/description/location/keywords, and orientation-adjusted width/height) and wire it into UploadPhoto (respecting form overrides) and scanPhotos.
3. Complete tags API: add ReplacePhotoTags (atomic transaction) and ListTags in store/service, add GET /api/tags, update PUT /api/photos/{id} to accept optional tag_names/tags update, and return attached tags from UploadPhoto.
4. Build cmd/cheese CLI supporting upload (single & batch with --location, --tags, --caption, --description), list, update, and delete using SAY_CHEESE_URL and SAY_CHEESE_TOKEN (Bearer auth).
5. Update frontend: add tags API hook (useTags), add tag chip editor with autocomplete in EditModal, and wire clickable tag pills + active tag filter chip in Gallery and Lightbox.
6. Add Go tests for EXIF/IPTC/XMP/dimension extraction, atomic tag replacement, GET /api/tags, and cheese CLI commands; verify with go test -v -race ./..., go vet ./..., and web bun run build.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Validation passed: go test -v -race ./... (23 tests including XMP/EXIF/dimension extraction, atomic tag replacement, and cmd/cheese CLI e2e), go vet ./..., go build ./..., and web bun run build.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added pure-Go EXIF/IPTC/XMP + orientation-adjusted dimension extraction via bep/imagemeta on upload and scanPhotos (with safe backfill for existing rows), added width/height SQLite columns, GET /api/tags, atomic tag updates on PUT /api/photos/{id}, tags returned on upload, EditModal tag chip editor with autocomplete, clickable tag filter pills + clear chip, and cmd/cheese CLI (upload/list/update/delete via Bearer token). Verified with go test -v -race ./..., go vet ./..., and bun run build.
<!-- SECTION:FINAL_SUMMARY:END -->
