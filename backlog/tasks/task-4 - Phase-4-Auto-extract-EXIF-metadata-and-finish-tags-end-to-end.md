---
id: TASK-4
title: 'Phase 4: Auto-extract EXIF/IPTC/XMP metadata, finish tags, and add cheese CLI'
status: To Do
assignee: []
created_date: '2026-12-18 00:06'
updated_date: '2026-12-18 00:12'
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
- [ ] #1 Uploading or scanning a photo automatically extracts EXIF fields (camera, lens, aperture, shutter speed, ISO, date taken) and image width/height when available while allowing manual overrides
- [ ] #2 Existing photos in the database can have width/height and missing EXIF backfilled safely via migration/startup or CLI tool
- [ ] #3 GET /api/tags returns all tags and PUT /api/photos/{id} supports updating a photo tags list atomically
- [ ] #4 UploadPhoto returns the created photo including its attached tags
- [ ] #5 EditModal allows adding and removing tags on a photo with autocomplete from existing tags
- [ ] #6 Clicking a tag pill in Gallery or Lightbox filters the gallery by that tag with a visible active-filter chip to clear it
- [ ] #7 Go tests cover EXIF/dimension extraction and tag CRUD/update flows
- [ ] #8 Embedded IPTC/XMP metadata (title/caption, description, keywords/tags, location) is extracted when present alongside EXIF
- [ ] #9 A lightweight cmd/cheese CLI supports upload (single or batch with --location, --tags, --caption), list, update, and delete via Bearer token auth
<!-- AC:END -->
