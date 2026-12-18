---
id: TASK-6
title: 'Phase 6: Streamline Docker build, update dependencies, and clean repo hygiene'
status: To Do
assignee: []
created_date: '2026-12-18 00:06'
labels:
  - devops
  - chore
  - phase-6
dependencies:
  - TASK-5
priority: low
type: chore
ordinal: 6000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Replace the slow Nix-in-Docker backend build stage with an official Go builder image, tidy Go and frontend dependencies, fix repo nits, and verify full end-to-end build and test health.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Dockerfile builds the Go backend with an official golang image instead of nixos/nix:latest and produces a working container with frontend and backend
- [ ] #2 go.mod and go.sum are tidied with direct dependencies accurately declared and a standard Go toolchain version
- [ ] #3 web/package.json upgrades tailwindcss and @tailwindcss/vite from 4.0.0-beta.7 to stable Tailwind CSS v4 with verified styling parity
- [ ] #4 Trailing-space filename rules.md   is renamed cleanly to rules.md and todo.md reflects completed items
- [ ] #5 Full verification passes: go test ./..., go vet ./..., bun run build (tsc + vite build)
<!-- AC:END -->
