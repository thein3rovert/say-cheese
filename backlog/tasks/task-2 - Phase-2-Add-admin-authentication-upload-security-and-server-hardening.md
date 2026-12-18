---
id: TASK-2
title: 'Phase 2: Add admin authentication, upload security, and server hardening'
status: Done
assignee:
  - '@opencode'
created_date: '2026-12-18 00:06'
updated_date: '2026-12-18 00:19'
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
- [x] #1 Mutating photo endpoints (upload, update, delete) reject unauthenticated requests with 401 Unauthorized
- [x] #2 Admin authentication uses a server-configured secret/password with signed HTTP-only session cookies and login/logout/session endpoints
- [x] #3 Visiting /admin shows a login screen when unauthenticated and unlocks admin controls (upload, edit, delete, logout) once authenticated
- [x] #4 Uploaded filenames are sanitized with filepath.Base and safe characters so path traversal is impossible
- [x] #5 Uploads enforce a hard maximum request body size via http.MaxBytesReader and validate real image content types via magic bytes
- [x] #6 CORS middleware sets Vary: Origin and only sends Access-Control-Allow-Credentials for allowed origins
- [x] #7 HTTP server configures explicit timeouts and handles SIGINT/SIGTERM with graceful shutdown and clean SQLite close
- [x] #8 Go tests cover auth middleware, upload path/size/type validation, and CORS behavior
- [x] #9 Mutating endpoints also accept Authorization: Bearer <token> authenticated via ADMIN_API_TOKEN for CLI and script usage
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Implement internal/auth package with constant-time ADMIN_PASSWORD login, HMAC-SHA256 signed HttpOnly session cookies, ADMIN_API_TOKEN Bearer auth, RequireAdmin middleware, and /api/auth/{login,logout,me} handlers.
2. Harden internal/handler/photo.go uploads: sanitizeFilename (neutralizing / and \ traversal), http.MaxBytesReader (50MB cap -> 413), and magic-byte image MIME validation (JPEG/PNG/GIF/WebP -> 400/415).
3. Fix internal/middleware/cors.go: always set Vary: Origin and emit CORS + Allow-Credentials headers only for matched allowed origins.
4. Wire auth routes, RequireAdmin protection on POST/PUT/DELETE /api/photos/*, safe SPA static path containment, explicit http.Server timeouts, and SIGINT/SIGTERM graceful shutdown in cmd/server/main.go.
5. Add frontend admin auth flow (web/src/api/auth.ts, web/src/components/AdminLogin.tsx, logout button and auth gate in App.tsx, credentials: include on API fetches).
6. Add Go tests for auth (cookie + Bearer + 401), upload sanitization/size/type rejection, and CORS, and verify with go test -v -race ./..., go vet ./..., and bun run build.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Validation passed: go test -v -race ./... (17 tests including auth cookie/Bearer/401, upload path/size/MIME, CORS), go vet ./..., go build ./..., and web bun run build (tsc + vite).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added HMAC-signed HttpOnly cookie + ADMIN_API_TOKEN Bearer auth protecting mutating endpoints and /admin login UI, sanitized upload filenames against traversal, enforced 50MB MaxBytesReader + magic-byte image MIME validation, fixed CORS Vary/Allow-Credentials, and added HTTP server timeouts and SIGINT/SIGTERM graceful shutdown. Verified with go test -v -race ./..., go vet ./..., and bun run build.
<!-- SECTION:FINAL_SUMMARY:END -->
