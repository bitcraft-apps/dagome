---
id: STEP-62
title: Name the log reserve when stronghold duty waits for logs
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-21T06:41:56Z'
updated_date: '2026-12-21T07:25:08Z'
labels: []
dependencies: []
ordinal: 57000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In the agent playtest the palisade stood at 8/12 for about 4000 ticks on both seeds while the stock showed 5 or 6 logs and every duty house said only "no logs". Duty starts a palisade segment only when the stronghold holds PalisadeCost+HouseCost logs, because it keeps HouseCost logs for a house, and nothing on screen says so. The player guessed the reserve. The duty stall now names the logs it waits for and the logs kept for a house, so the player can choose to build a house or add a woodcutter.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestDutyReserveStall: with 6 logs in the stronghold a duty house stall names the 7 logs it needs and the 5 kept for a house, built from PalisadeCost and HouseCost
- [x] #2 The window and textplay show the same stall text
- [x] #3 docs/history.md stall wording is updated
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Build the duty stall in nextWall from PalisadeCost+HouseCost and HouseCost.
2. Add TestDutyReserveStall; use the new text in the other duty and textplay tests.
3. Update the stall wording in docs/history.md; compare a window picture with textplay.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Validated: nextWall blocked below PalisadeCost+HouseCost logs and said only no logs. TestDutyReserveStall and TestRun fail on the old text. The text says in stock so that 7 is not read as 7 more logs. A window picture and textplay with the same script at 5 logs show the same stall.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A duty house without enough logs now shows: needs 7 logs in stock: 5 kept for a house, built from PalisadeCost and HouseCost. The window and textplay draw the same stall text. The rule itself is unchanged. go vet ./... and go test ./... pass.
<!-- SECTION:FINAL_SUMMARY:END -->
