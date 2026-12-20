---
id: STEP-56
title: Set the scenario goal and win state
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-20T21:29:42Z'
updated_date: '2026-12-20T21:44:12Z'
labels: []
dependencies: []
ordinal: 51000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The milestone 1 playtest showed no goal or win state: the player guessed 100 households, watched the palisade reach 12/12 with no message, and could not see a tick count or hold progress. The game now shows the scenario goal from `docs/design.md`: the ring is complete and a target number of households (households not hungry) stays fed for a hold time. The screen shows the tick count, the fed household count, hold progress and a win message; the two goal numbers are named provisional constants for the balance task to finalize from balance runs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestScenarioGoal: with the ring complete and GoalHouseholds households fed continuously for GoalHoldTicks the world reports a win; a household going hungry or the ring becoming incomplete clears it
- [x] #2 The window and textplay show the tick count, the fed household count, hold progress and a win message when the goal is met
- [x] #3 The goal household count and hold time are named constants marked provisional until the balance task sets them from balance runs
- [x] #4 `go vet ./...`, `go test ./...` and `go run ./balance` pass with the balance report unchanged
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add Ticks, hold and won state to World with provisional GoalHouseholds and GoalHoldTicks constants and a shared Status line for window and textplay.
2. Add TestScenarioGoal covering win, hunger clearing and incomplete ring clearing, plus status text tests for window/textplay.
3. Update main.go and textplay to show tick, fed households, hold progress and win message.
4. Update docs/history.md with the Scenario goal entry and refresh docs/design.md wording.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented goal hold state and shared window/textplay status; documented the invented goal. Verified with go vet ./..., go test -count=1 ./..., and go run ./balance showing the report unchanged.

Added TestWindowShowsWinStatus driving the same command script as the proof image to a win in the window's game path.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added the scenario goal and win state: the ring must be complete with GoalHouseholds (4) households fed for GoalHoldTicks (7200) ticks, clearing on hunger or an incomplete ring. Both provisional constants are marked for STEP-57. The window and textplay share World.Status showing tick count, fed households, hold progress and a win message. Updated docs/history.md and docs/design.md. go vet ./..., go test -count=1 ./... and go run ./balance pass with the balance report unchanged.
<!-- SECTION:FINAL_SUMMARY:END -->
