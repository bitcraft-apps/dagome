---
id: STEP-19
title: Check every pull request with go vet and go test
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-17T19:07:29Z'
updated_date: '2026-12-17T19:16:26Z'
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
- [x] #1 GitHub Actions runs go vet ./... and go test ./... on every pull request and push to main
- [x] #2 A failing vet warning or test turns the check red and a clean run turns it green
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add a GitHub Actions workflow that runs go vet ./... and go test ./... on pull_request and on push to main, with Go from go.mod.
2. Verify locally that a clean run passes and that a failing vet warning or test fails.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Added .github/workflows/ci.yml: on pull_request and push to main, ubuntu-latest with actions/checkout@v4, actions/setup-go@v5 using go-version-file go.mod, then go vet ./... and go test ./...

Verified locally: go vet ./... and go test ./... pass clean; a temporary fmt.Printf mismatch makes go vet exit non-zero and a temporary t.Fatal test makes go test exit non-zero.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added a GitHub Actions CI workflow that runs go vet ./... and go test ./... on every pull request and push to main, using the Go version in go.mod. Verified clean go vet and go test pass locally, and that a vet warning or failing test makes the corresponding command fail.
<!-- SECTION:FINAL_SUMMARY:END -->
