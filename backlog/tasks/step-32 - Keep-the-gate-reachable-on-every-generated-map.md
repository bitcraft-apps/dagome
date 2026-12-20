---
id: STEP-32
title: Keep the gate reachable on every generated map
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-18T09:30:59Z'
updated_date: '2026-12-20T18:25:28Z'
labels: []
dependencies:
  - STEP-15
ordinal: 33000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On some maps water lies next to the palisade ring, so the complete ring cuts the stronghold off: on 6 of the seeds 1 to 100 (7, 9, 63, 75, 92 and 93) almost no land can be reached from it and no load can be delivered. On 5 more (42, 45, 46, 84 and 99) a small pocket of land is cut off. The game window always uses seed 1, which is not affected, so this matters once maps vary. The stronghold now always stands where its gate stays connected to the rest of the land.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestGateReachable: on each of the seeds 1 to 100, once the ring is complete, the stronghold has a path to every tile where a house can be placed
- [x] #2 TestStrongholdPosition: on the game map the stronghold still stands at (31,31)
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add TestGateReachable and see it fail on the 11 seeds.
2. Take the flood fill out of Generate so that placement can use it too.
3. Let strongholdFits refuse a spot where the complete ring would cut off any land, forest included, because a chopped forest tile can hold a house.
4. Update docs/history.md, run the gates, open a draft PR.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
TestGateReachable fails on the old placement for exactly the 11 seeds named above and passes now. It checks all land, forest included, which covers every house tile. Generate gives the same maps as before on seeds 1 to 2000, and on seeds 1 to 100 only the 11 strongholds move. Every seed from 1 to 5000 still has a spot, at most 9 tiles from the wanted one.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
PlaceStronghold now also refuses a spot where the complete palisade would cut any land off from the gate, and takes the next nearest one. The flood fill of Generate moved to Map.fill so that placement can use it. Covered by TestGateReachable and TestStrongholdPosition; docs/history.md updated. go vet ./... and go test ./... pass.
<!-- SECTION:FINAL_SUMMARY:END -->
