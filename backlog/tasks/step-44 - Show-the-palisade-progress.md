---
id: STEP-44
title: Show the palisade progress
status: Done
assignee: []
created_date: '2026-12-19T09:05:43Z'
updated_date: '2026-12-20T18:03:56Z'
labels: []
dependencies:
  - STEP-37
  - STEP-47
ordinal: 26400
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Nothing says how much of the palisade stands or what the rest costs. In the agent playtest of milestone 1 the player blamed lost logs on palisade upkeep, which does not exist. The finished ring is part of the goal, and since STEP-47 the player decides when a household works on it, so he needs to see how far it is. This task first also covered the hearth, which STEP-46 removes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestPalisadeStatus: the text counts the palisade tiles built and needed from an empty to a full ring, also when water shortens the ring
- [x] #2 The game window and textplay show the same status
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add PalisadeStatus to sim: tiles built, tiles needed and the logs per tile
2. Show it under the stocks in the window and in textplay
3. Test it from an empty to a full ring, with and without water
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The line also names the price of one tile, because the description asks what the rest costs. The text above the stronghold moved up one tile, so that it no longer covers the ring.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The window and textplay show how many palisade tiles stand, how many the ring needs and that each costs 2 logs, from one PalisadeStatus in sim. TestPalisadeStatus covers an empty to a full ring with and without water. go vet and go test pass, and a picture drawn by the real Draw code shows the line.
<!-- SECTION:FINAL_SUMMARY:END -->
