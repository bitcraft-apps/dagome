---
id: STEP-15
title: Block walkers at the palisade except the gate
status: Done
assignee: []
created_date: '2026-12-17T19:03:01Z'
updated_date: '2026-12-18T08:29:57Z'
labels: []
dependencies:
  - STEP-14
ordinal: 16000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A complete palisade does nothing yet. It now blocks walkers, who path around it and pass through a fixed two-tile gate on the south side in line with the stronghold; a woodcutter outside the wall reaches the stronghold only through the gate. The fixed south gate is invented, marked in docs/history.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestGate: with the ring complete a walker outside reaches the stronghold only through the south gate and the wall tiles are never walked
- [x] #2 go run . shows woodcutters going round to the gate
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Give World its own A* graph that leaves out the closed wall, and use it for every path search.
2. When the last ring tile is raised, block the ring except the two south gate tiles and reroute everyone who stands on or is about to cross it.
3. Skip trees under the wall when a woodcutter looks for work.
4. Draw the gate tiles in their own colour.
5. Add TestGate and update docs/history.md.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
go vet ./... and go test ./... pass. Ran the game with three houses: the ring closed after the woodcutters brought 14 logs, and they then walked round to the south gate and back out through it. Two ring tiles on the game map are forest, so trees under the closed wall are no longer targets.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The complete palisade now blocks walkers except at the two ring tiles south of the stronghold, drawn in light tan. The gate tiles are raised and paid for with the ring. When the ring closes, anyone on or about to cross the wall gets a new path and a carried log is kept. TestGate covers hauling through the gate, closing, trees under the wall and the generated map.
<!-- SECTION:FINAL_SUMMARY:END -->
