---
id: STEP-24
title: Clear forest under palisade segments
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-18T08:29:19Z'
updated_date: '2026-12-18T09:36:51Z'
labels: []
dependencies:
  - STEP-14
ordinal: 25000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A forest tile on the palisade ring currently gets a wall while its trees and wood stay underneath, so woodcutters can still target trees inside the wall and the forest hides behind it. Raising a palisade segment on a forest tile now clears the tile to grass with no wood, so the ring has no standing trees inside it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestPalisade: a palisade segment raised on a forest ring tile clears it to grass with no wood
- [x] #2 go run . shows the wall standing on cleared ground where the forest tile was
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add a forest ring tile case to TestPalisade and see it fail.
2. Clear the tile to grass with no wood in buildPalisade, before the ring closes.
3. Drop the check for trees under the closed wall in findTree, which can no longer match, and move the tree in TestGate to the last ring tile.
4. Make the ground under the palisade visible in main.go if the wall hides it.
5. Update docs/history.md, run the gates and check the running game.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
TestPalisade/clears_forest failed before the change and passes after it. go vet ./... and go test ./... pass. The opaque wall square hid its whole tile, so main.go now draws each segment 1 px inside the tile. Checked in a rendered frame of seed 1 with the ring complete: the three forest ring tiles show grass around the wall.

Merged main with STEP-17 and STEP-29. The tree search moved to nearestTree, so the check for trees under the wall was dropped there. The hearth now stops at 5 logs, so the forest case in TestPalisade expects no firewood burnt.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Raising a palisade segment on a forest tile clears it to grass with no wood; the wood is lost, not stocked. findTree no longer checks for trees under the closed wall, because none can be there. Palisade segments are drawn 1 px inside their tile so the cleared ground shows. Covered by TestPalisade and TestGate; docs/history.md marks the instant clearing and the lost wood as simplified.
<!-- SECTION:FINAL_SUMMARY:END -->
