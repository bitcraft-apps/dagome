---
id: STEP-63
title: Show that the goal hold waits for the finished palisade
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-21T06:41:59Z'
updated_date: '2026-12-21T07:29:07Z'
labels: []
dependencies: []
ordinal: 58000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In the agent playtest the goal line read "households fed 4 (need 4), hold 0/10800" for about 29000 ticks, from tick 11100 to the ring's completion at 40500. The player had to guess that the hold counts only once the ring is complete; it learned this from the win text. The goal line now says so while the ring is incomplete.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestGoalLineWaitsForRing: with the ring incomplete and GoalHouseholds households fed, the goal line says the hold waits for the palisade; with the ring complete it does not
- [x] #2 The window and textplay show the same goal line
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add TestGoalLineWaitsForRing and update TestScreen; both fail on the old text.
2. Add a line under the goal in World.Status, which the window and textplay share, while PalisadeLeft is not 0.
3. Update the Scenario goal section of docs/history.md.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The note stands on its own line under the goal: at the end of the goal line the window cut it off at the right edge. It shows whenever the ring is incomplete, also with fewer than GoalHouseholds fed. The same commands in the window (-picture) and in textplay show the same text.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
While the palisade ring is incomplete, the status says under the goal: the hold waits for the full palisade. Only the text changes; the goal rule is the same. TestGoalLineWaitsForRing covers both cases and TestScreen the textplay screen; go vet ./... and go test ./... pass.
<!-- SECTION:FINAL_SUMMARY:END -->
