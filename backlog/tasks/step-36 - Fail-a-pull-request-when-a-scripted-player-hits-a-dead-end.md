---
id: STEP-36
title: Fail a pull request when a scripted player hits a dead end
status: Done
assignee:
  - '@pi'
created_date: '2026-12-18T10:29:23Z'
updated_date: '2026-12-20T19:55:40Z'
labels: []
dependencies:
  - STEP-35
  - STEP-30
ordinal: 37000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The balance report (STEP-35) only informs, so a step that makes the game unwinnable could still be merged by someone who does not read it. A dead end is never wanted (rule 3 in docs/design.md), so it now fails the check. The other numbers stay for comparison only, because a slower or faster game is a design choice and not an error.

In a prototype the player who ignores trees got stuck on 13 of 20 maps, so this waits for STEP-30, which refuses such a first house.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestNoDeadEnds: none of the four scripted players hits a dead end on seeds 1 to 20 within 20000 ticks
- [x] #2 A failure names the player, the seed and the tick of the last log, so the game can be replayed
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Track the tick of the last log in the balance play loop
2. Add TestNoDeadEnds over seeds 1 to 20, with a failure naming player, seed and last log tick
3. Update docs/design.md and close the task in the same commit
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
play() now tracks the tick a woodcutter's log last reached the stronghold via totalLogs, so spending on a house or palisade in the same tick does not hide it. TestNoDeadEnds runs all four players on seeds 1 to 20 for 20000 ticks and reports player, seed and last log tick. Simplified pass tightened the docs sentence only.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The balance package now fails go test when any of the four scripted players hits a dead end on seeds 1 to 20 within 20000 ticks. The failure names the player, seed and tick of the last log so the game can be replayed. docs/design.md notes that a dead end fails the check. Verified with go vet ./..., go test ./... and go run ./balance.
<!-- SECTION:FINAL_SUMMARY:END -->
