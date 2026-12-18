---
id: TASK-2
title: 'Phase 2: Add admin authentication, upload security, and server hardening'
status: To Do
assignee: []
created_date: '2026-12-18 00:06'
updated_date: '2026-12-18 00:12'
labels:
  - backend
  - security
  - frontend
  - phase-2
dependencies:
  - TASK-1
priority: high
type: enhancement
ordinal: 2000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Protect /admin and all mutating API endpoints with server-side authentication, close upload and path-handling vulnerabilities, fix CORS behavior, and add HTTP timeouts and graceful shutdown.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Mutating photo endpoints (upload, update, delete) reject unauthenticated requests with 401 Unauthorized
- [ ] #2 Admin authentication uses a server-configured secret/password with signed HTTP-only session cookies and login/logout/session endpoints
- [ ] #3 Visiting /admin shows a login screen when unauthenticated and unlocks admin controls (upload, edit, delete, logout) once authenticated
- [ ] #4 Uploaded filenames are sanitized with filepath.Base and safe characters so path traversal is impossible
- [ ] #5 Uploads enforce a hard maximum request body size via http.MaxBytesReader and validate real image content types via magic bytes
- [ ] #6 CORS middleware sets Vary: Origin and only sends Access-Control-Allow-Credentials for allowed origins
- [ ] #7 HTTP server configures explicit timeouts and handles SIGINT/SIGTERM with graceful shutdown and clean SQLite close
- [ ] #8 Go tests cover auth middleware, upload path/size/type validation, and CORS behavior
- [ ] #9 Mutating endpoints also accept Authorization: Bearer <token> authenticated via ADMIN_API_TOKEN for CLI and script usage
<!-- AC:END -->
