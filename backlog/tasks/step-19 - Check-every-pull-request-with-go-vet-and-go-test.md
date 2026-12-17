---
id: STEP-19
title: Check every pull request with go vet and go test
status: To Do
assignee: []
created_date: '2026-12-17T19:07:29Z'
labels: []
dependencies: []
ordinal: 20000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Every commit must pass go vet ./... and go test ./..., but nothing checks it on GitHub, so a broken step can merge. A GitHub Actions workflow runs go vet ./... and go test ./... on every pull request and on pushes to main, and the result shows on the PR. This is developer tooling, not a game element, so docs/history.md needs no entry.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 GitHub Actions runs go vet ./... and go test ./... on every pull request and push to main
- [ ] #2 A failing vet warning or test turns the check red and a clean run turns it green
<!-- AC:END -->
