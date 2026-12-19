---
id: STEP-42
title: Let a player with spare logs build on open land
status: Done
assignee: []
created_date: '2026-12-19T09:05:40Z'
updated_date: '2026-12-19T22:08:10Z'
labels: []
dependencies:
  - STEP-30
ordinal: 42000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A player with plenty of logs is refused a house for a misleading reason. With 1179 logs a house on open land gives "not enough wood: a house needs 5 wood in range" once no woodcutter household has 5 wood left in range, and once the wood of the map is gone no house can be built anywhere. The refusal (STEP-30) exists to stop a player from spending the last logs on a house that brings none in, but it does not look at the stock. A house on a tile with too little wood in range is now refused only when paying for it would leave less than the price of another house and no woodcutter household has enough wood in range. The player can then choose farmland far from the trees and still keeps the logs for a woodcutter. With the 10 starting logs the first house may stand on open land, and the second must then be near trees. STEP-40 hardens the same refusal: its refusal cases hold only with less than 10 logs in stock. Found in the agent playtest of milestone 1.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestRichPlayerBuildsOnOpenLand: with no woodcutter household that has wood in range, a house on open land is accepted with 10 logs and refused with a reason, no new house and unchanged logs with 9
- [x] #2 TestOpenLandRecovery: after a first house on open land, the palisade and the hearth leave enough logs for a house near trees, and its woodcutter brings logs in
- [x] #3 The House section of docs/history.md describes the changed rule and marks it as invented
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. PlaceHouse: skip the wood check when paying leaves at least HouseCost logs; name that condition in the refusal
2. Add TestRichPlayerBuildsOnOpenLand and TestOpenLandRecovery; run TestPlaceHouseNeedsTrees with 9 logs
3. Update the House section of docs/history.md
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A house with too little wood in range is refused only when paying would leave less than the price of another house (fewer than 10 logs) and no woodcutter household has enough wood in range. The refusal now names both ways out: 5 wood in range or 10 logs in stock. TestPlaceHouseNeedsTrees now starts with 9 logs, because 10 no longer refuses. Checked with go vet, go test and a textplay run on seed 1.
<!-- SECTION:FINAL_SUMMARY:END -->
