---
id: STEP-23
title: Run the board export with a read-only token
status: Done
assignee:
  - '@claude'
created_date: '2026-12-18T08:12:59Z'
updated_date: '2026-12-18T08:13:39Z'
labels: []
dependencies: []
ordinal: 24000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The board workflow runs third-party npm code (backlog.md and its dependencies) with the repository's default GitHub token. If one of those packages were malicious, it could push commits or edit releases on a push to main. The workflow now gives its jobs only read access to the repository contents; the deploy job keeps its own Pages permissions. This is developer tooling, not a game element, so docs/history.md needs no entry.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The board workflow sets permissions contents: read at the top level, and actionlint passes
- [x] #2 The export check still passes on the pull request
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add top-level permissions contents: read to .github/workflows/pages.yml; the deploy job keeps its own pages and id-token permissions.
2. Run actionlint, go vet and go test; confirm the export check on the PR.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Added top-level permissions: contents: read to .github/workflows/pages.yml. The deploy job's own permissions block (pages: write, id-token: write) replaces it for that job, and actions/deploy-pages needs nothing else. actionlint, go vet ./... and go test ./... pass locally. The export check on the PR confirms checkout and export work with the read-only token.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The board workflow now runs with a read-only repository token, so backlog.md or one of its npm dependencies can no longer push commits or edit releases. The deploy job keeps only its Pages permissions. Found by code review of STEP-20.
<!-- SECTION:FINAL_SUMMARY:END -->
