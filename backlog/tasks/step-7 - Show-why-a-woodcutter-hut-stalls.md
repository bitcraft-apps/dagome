---
id: STEP-7
title: Show why a woodcutter hut stalls
status: Done
assignee:
  - '@claude'
created_date: '2026-12-17T16:35:57Z'
updated_date: '2026-12-17T16:41:00Z'
labels: []
dependencies:
  - STEP-6
ordinal: 8000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
When a woodcutter has no work, nothing on screen says why. A woodcutter now only chops forest within a work range of 6 tiles (Manhattan) from his hut. When no forest with wood is left in range, he stands at the hut and the hut shows the label 'no trees'. The label goes away if forest in range has wood again.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestWoodcutterRange: on a hand-made map with forest only 8 tiles away, the woodcutter stays at the hut and the hut reports the stall reason 'no trees'
- [x] #2 TestWoodcutterRange: with forest 4 tiles away, he chops it and there is no stall reason
- [x] #3 go run .: a hut placed far from any forest shows 'no trees'
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add WorkRange = 6; findTree searches only forest within range of the hut.
2. Add Hut.Stall; findTree sets it to "no trees" when no target, else empty. Without a target the woodcutter walks home.
3. Draw the stall label under the hut in main.go.
4. Add TestWoodcutterRange; move the far forest in TestWoodcutter into range.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Verified AC #3 under Xvfb: a hut at tile 22,10 on the seed-1 map (7+ tiles from any forest) shows 'no trees' under it.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Woodcutters only chop forest within WorkRange = 6 (Manhattan) of their hut. findTree scans that diamond only; with no reachable forest with wood in range, the woodcutter walks home and the hut's Stall is 'no trees', which main.go draws under the hut. Stall clears as soon as findTree finds forest in range again. TestWoodcutterRange covers the stall and its clearing; TestWoodcutter's far forest moved from 7 to 6 tiles to stay in range.
<!-- SECTION:FINAL_SUMMARY:END -->
