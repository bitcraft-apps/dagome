---
id: STEP-40
title: Harden the house wood refusal tests
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-18T11:28:41Z'
updated_date: '2026-12-20T18:52:07Z'
labels: []
dependencies:
  - STEP-30
ordinal: 40000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The STEP-30 wood refusal tests only cover 0 wood in range and exactly 5 wood in range. A placement beside partly used trees, a forest tile cut off by water, a farmer household with wood in range, and the refusal reaching the screen can regress without a failing headless test. Cover those cases so the house wood refusal rule cannot drift unnoticed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestPlaceHouseNeedsTrees: a tile with 1 to 4 reachable wood and a tile whose only forest in range is cut off by water are both refused with no house added and logs unchanged
- [x] #2 TestFarmhouseOnOpenLand: a farmer household with enough wood in range does not unlock a house on open land
- [x] #3 TestPlaceMessage: the wood refusal reaches the game message and says why
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Extend TestPlaceHouseNeedsTrees with too-little reachable wood and forest cut off by water, keeping logs unchanged.
2. Add a farmer household with enough wood in range that does not unlock open-land placement.
3. Cover the wood refusal message in TestPlaceMessage and run go vet ./... and go test ./....
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
TestPlaceHouseNeedsTrees now covers 1–4 reachable wood and a forest pocket cut off by water, with logs below 2*HouseCost as STEP-42 requires; both refusals leave houses and logs unchanged. TestFarmhouseOnOpenLand adds a farmer household with enough wood in range that does not unlock open land. TestPlaceMessage now checks the wood refusal text on screen.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
House wood refusal tests cover partly used trees (1–4 wood), forest cut off by water, a farmer household that does not unlock open land, and the refusal message on screen. go vet ./... and go test ./... pass.
<!-- SECTION:FINAL_SUMMARY:END -->
