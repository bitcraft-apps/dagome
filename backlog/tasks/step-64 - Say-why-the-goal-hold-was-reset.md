---
id: STEP-64
title: Say why the goal hold was reset
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-21T06:42:01Z'
updated_date: '2026-12-21T07:33:52Z'
labels: []
dependencies: []
ordinal: 59000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In the agent playtest the hold fell from 1570 to 50 between two screens, both showing 6 or more households fed. A single tick with fewer than GoalHouseholds fed households resets the hold, and nothing said so. When the hold resets after it has started, a notice names the tick and the fed count, so the player learns that grain ran short and can add a farmer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestHoldResetNotice: with the ring complete and the hold above 0, a household going hungry so that fewer than GoalHouseholds are fed shows a notice with the tick and the fed and needed counts
- [x] #2 The notice stays on screen for as long as a field renewal notice and the window and textplay show it
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add TestHoldResetNotice; it fails on the current code, which shows no notice.
2. Remember the tick and the fed count when too few fed households clear a started hold, and show them in World.Status, which the window and textplay share, for FieldNoticeTicks.
3. Update the Scenario goal section of docs/history.md.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The notice has its own line and state, so a field renewal notice cannot replace it. It says no grain, because an empty granary is the only thing that makes a household hungry. It also shows when hunger clears the hold after a win. The same commands in the window (-picture) and in textplay show the same text, and go run ./balance prints the same report as before.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
When hunger clears a hold that has started, the status says for FieldNoticeTicks: hold reset at tick T: no grain, fed F (need N). Only the text changes; the goal rule is the same. TestHoldResetNotice covers the text, when it disappears and that hunger at hold 0 shows no new notice; go vet ./... and go test ./... pass.
<!-- SECTION:FINAL_SUMMARY:END -->
