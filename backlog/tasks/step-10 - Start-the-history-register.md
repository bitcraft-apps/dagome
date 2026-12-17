---
id: STEP-10
title: Start the history register
status: Done
assignee: []
created_date: '2026-12-17T19:02:20Z'
updated_date: '2026-12-17T21:19:24Z'
labels: []
dependencies:
  - STEP-9
ordinal: 11000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Mechanics, wares, buildings and chains must be historically correct for the Piast era, and invented or simplified parts must be visible. Add docs/history.md with one section for every game element already built or queued: stronghold, house, woods, logs, forest, palisade, gate, granary, field, grain, firewood, eating. Each section has the fields In game, Historical basis, Evidence, Invented or simplified and Confidence (documented, inferred or invented). Every PR that adds or changes an element updates its section.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/history.md has a section for every game element already built or queued, each with all five fields and a confidence
- [x] #2 go vet ./... and go test ./... pass unchanged; no game code changes
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added docs/history.md with a section for each built or queued game element (stronghold, house, woods, logs, forest, palisade, gate, granary, field, grain, firewood, eating). Each has In game, Historical basis, Evidence, Invented or simplified and Confidence. The current woodcutter hut is marked invented until STEP-11 makes it a house. No game code changed; go vet and go test pass.
<!-- SECTION:FINAL_SUMMARY:END -->
