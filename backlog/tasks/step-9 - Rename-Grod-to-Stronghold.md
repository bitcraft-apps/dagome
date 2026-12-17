---
id: STEP-9
title: Rename Grod to Stronghold
status: Done
assignee: []
created_date: '2026-12-17T19:02:08Z'
updated_date: '2026-12-17T19:16:22Z'
labels: []
dependencies: []
ordinal: 10000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
English wording should name the 2x2 landmark the stronghold; the code, tests and comments still use the Polish word. Refactor only: the landmark stays 2x2 at the same place with the same behaviour.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestStrongholdPosition: the stronghold sits at (31,31) on the seeded map
- [x] #2 No Grod wording is left in code, tests, comments or on screen; go run . plays as before
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Renamed the Grod type, field, constant, functions, files and all comments/strings to Stronghold. Pure refactor: same 2x2 landmark at (31,31). TestStrongholdPosition passes; go vet and go test pass; go run . shows the same map with the stronghold at the centre.
<!-- SECTION:FINAL_SUMMARY:END -->
