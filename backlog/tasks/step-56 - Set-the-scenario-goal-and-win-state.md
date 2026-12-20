---
id: STEP-56
title: Set the scenario goal and win state
status: To Do
assignee: []
created_date: '2026-12-20T21:29:42Z'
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
- [ ] #1 TestScenarioGoal: with the ring complete and GoalHouseholds households fed continuously for GoalHoldTicks the world reports a win; a household going hungry or the ring becoming incomplete clears it
- [ ] #2 The window and textplay show the tick count, the fed household count, hold progress and a win message when the goal is met
- [ ] #3 The goal household count and hold time are named constants marked provisional until the balance task sets them from balance runs
- [ ] #4 `go vet ./...`, `go test ./...` and `go run ./balance` pass with the balance report unchanged
<!-- AC:END -->
