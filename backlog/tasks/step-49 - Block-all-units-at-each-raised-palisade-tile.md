---
id: STEP-49
title: Block all units at each raised palisade tile
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-20T18:32:41Z'
updated_date: '2026-12-20T18:35:35Z'
labels: []
dependencies:
  - STEP-47
ordinal: 47000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A raised palisade tile blocks nobody until the whole ring is complete, so workers and walkers cross a visible wall and the gate means nothing while building. The owner asked that a built palisade stop every unit, his own workers included, from the moment its tile stands. Entry is then only through the two south gate tiles, which stay passable whether raised or not, or through ring tiles not yet raised. A unit standing on a tile as it goes up may walk off it but never back on. This corrects the blocking rule of STEP-15; no price, stock or rate changes, and the south gate always leaves a way in and out so the economy cannot be sealed off.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestPalisadeBlocksAsItRises: with a partial ring on the open-land map, its raised non-gate tiles block every unit at once, the south gate tiles stay walkable before the ring is complete, and units pass only through gaps or the gate
- [x] #2 A worker who raises the tile under his feet walks off it, and any unit whose path crosses a newly raised tile gets a new path without entering a wall tile
- [x] #3 docs/history.md says raised palisade tiles block all units immediately and the gate stays open, instead of saying the palisade blocks nobody until its last tile stands
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
3. Add TestPalisadeBlocksAsItRises, update gate tests, and update docs/history.md
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Test-first: TestPalisadeBlocksAsItRises failed on old code because raised partial tiles were not walled. Implemented per-tile walling in raise with reroute; dropped ring-completion-only closePalisade. Rerouted duty workers carrying palisade logs return them instead of raising an old target. go test ./... and go vet ./... pass.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Every raised palisade tile except the two south gate tiles now blocks all units at once, and units standing on or crossing a new wall reroute; builders step off the tile they raised. Gate tiles stay passable whether raised or not, and raised gaps are the only other openings. Added TestPalisadeBlocksAsItRises and updated TestGate and docs/history.md. go test ./... and go vet ./... pass.
<!-- SECTION:FINAL_SUMMARY:END -->
