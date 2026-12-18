---
id: STEP-33
title: Place the stronghold on grass, not forest
status: Done
assignee: []
created_date: '2026-12-18T09:35:36Z'
updated_date: '2026-12-18T10:26:59Z'
labels: []
dependencies: []
ordinal: 34000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
PlaceStronghold accepts any walkable tile, forest included, so the stronghold can stand on trees. The stronghold stands from the start (it is never built), so it should stand on open ground, not on forest that would have had to be cleared first. Forest under the stronghold also left a tree on the stronghold's top-left tile that a woodcutter could chop but never deliver. The stronghold now stands only on four grass tiles; if the map has no such spot, the stronghold is not placed. Every one of 300 generated maps had an all-grass 2×2 spot within 8 tiles of the desired centre.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestStronghold: PlaceStronghold skips forest and places the stronghold only on four grass tiles
- [x] #2 TestStronghold: PlaceStronghold returns ok=false on a map with no 2×2 grass
- [x] #3 TestWoodcutter: a woodcutter next to the stronghold in a generated world keeps delivering logs
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Change stronghold placement to accept only four Grass tiles and add the two TestStronghold cases.
2. Add the generated-world woodcutter delivery test in TestWoodcutter and update docs/history.md if it describes stronghold placement.
3. Run go vet ./... and go test ./..., check the acceptance criteria and close STEP-33.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
strongholdFits requires Grass; two TestStronghold cases and a generated-world case in TestWoodcutter added; docs/history.md updated.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
PlaceStronghold now requires all four stronghold tiles to be grass, so the ring search skips forest; without a 2x2 grass spot it returns ok=false and NewWorld panics as before. Added TestStrongholdOnGrass, TestStrongholdAvoidsForest, TestStrongholdRefusesWithoutGrass, and a generated-world delivery case in TestWoodcutter. Updated docs/history.md. Verified: go vet ./... and go test ./... pass.
<!-- SECTION:FINAL_SUMMARY:END -->
