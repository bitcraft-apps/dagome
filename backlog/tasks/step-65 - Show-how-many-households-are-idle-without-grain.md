---
id: STEP-65
title: Show how many households are idle without grain
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-21T06:42:04Z'
updated_date: '2026-12-21T07:45:49Z'
labels: []
dependencies: []
ordinal: 60000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In the agent playtest's starvation test, logs stood still at 47 and the only sign was "no grain" on each house in the list. Hungry households that are not farmers stop work. The status lines now sum it up, so the shortage is seen at once and the player knows to add a farmer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestIdleWithoutGrainLine: with an empty granary and two hungry woodcutters the status shows 2 households idle with no grain; with none idle the line is absent
- [x] #2 The window and textplay show the same line
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add TestIdleWithoutGrainLine; it fails on the current code, which shows no such line.
2. Count the hungry households that are not farmers in World.Status, which the window and textplay share, and show the count while it is above 0.
3. Update the Eating section of docs/history.md.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The count covers every hungry household that is not a farmer, also one with no job: the same houses that show no grain. The same commands in the window (-picture) and in textplay show the same line, and go run ./balance prints the same report as before.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
While hungry households that are not farmers stand idle, the status says how many: N households idle with no grain. Only the text changes. TestIdleWithoutGrainLine covers two hungry woodcutters, the singular, hungry farmers not counted and no line when all are fed; go vet ./... and go test ./... pass.
<!-- SECTION:FINAL_SUMMARY:END -->
