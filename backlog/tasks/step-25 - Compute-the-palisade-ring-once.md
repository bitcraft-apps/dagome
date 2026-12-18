---
id: STEP-25
title: Compute the palisade ring once
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-18T08:29:20Z'
updated_date: '2026-12-18T09:19:29Z'
labels: []
dependencies:
  - STEP-14
ordinal: 26000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Every tick recalculates the palisade ring from the map even though the stronghold and terrain never move, adding needless work to the tick path. This refactor removes that repeated recalculation; the wall, costs, timing and water skipping stay exactly the same.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestPalisade: the same 12 land ring tiles are still walled tile by tile and water tiles are skipped
- [x] #2 TestSpeed: the same world at every speed and paused frames change nothing
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Keep the ring in the world and compute it on first use; the stronghold never moves and water never changes.
2. Use it in buildPalisade and PlaceHouse.
3. Check in TestPalisade that buildPalisade no longer allocates a ring on each call.
4. Run go vet ./... and go test ./..., simplify, open a draft PR, review, watch CI.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
TestPalisade and TestSpeed pass. TestPalisade now also checks that buildPalisade allocates nothing once the ring is known; with the cache switched off it fails with 3 allocations per call.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The world now computes the palisade ring on first use and keeps it, so buildPalisade and PlaceHouse no longer recalculate it. The wall, costs, timing and water skipping are unchanged. go vet ./... and go test ./... pass.
<!-- SECTION:FINAL_SUMMARY:END -->
