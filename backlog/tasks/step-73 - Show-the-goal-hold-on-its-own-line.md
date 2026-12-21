---
id: STEP-73
title: Show the goal hold on its own line
status: Done
assignee:
  - '@pi'
created_date: '2026-12-21T09:14:00Z'
updated_date: '2026-12-21T10:41:27Z'
labels: []
dependencies:
  - STEP-69
documentation:
  - docs/design.md
ordinal: 68000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In the side panel the goal line wraps in the middle of the hold, so its label stands at the end of one line and its numbers on the next. The hold is the progress the player watches to win, so it must read at a glance. A comment in the status code also still says that the line about the full palisade is separate to fit the window, but the panel now wraps text by itself.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestGoalStatus: the status has a line that starts with the hold and its ticks, and the line with the fed households does not contain the hold
- [x] #2 In a -picture image of the panel neither the goal line nor the hold line wraps, also at the full hold
- [x] #3 textplay shows the same lines as the panel
- [x] #4 No comment says that a status line is separate to fit the window
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Split the goal line in sim.Status into a fed line and its own hold line, update the goal tests and the separate-to-fit comment.
2. Update textplay screen expectation and add a headless panel test that the goal and hold lines do not wrap, then prove it with a -picture image at full hold.
3. Run go vet and go test, simplify, open a draft PR with visual proof, review and watch CI.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Wrapped-panel proof: -picture at tick 105000 (hold 10800/10800) shows 'goal: households fed 4 (need 4)' and 'hold 10800/10800 ticks' each on one line. TestGoalLinesFitPanel measures both lines at 231 px against the 272 px panel text width. TestGoalStatus proves the split lines in sim.Status, and textplay tests show the same lines.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Split the status goal line into a fed-households line and its own hold line, removed the stale fit-the-window comment, and updated sim, main panel-fit and textplay tests. go vet and go test ./... pass; -picture at full hold confirms neither line wraps.
<!-- SECTION:FINAL_SUMMARY:END -->
