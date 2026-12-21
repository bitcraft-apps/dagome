---
id: STEP-71
title: Mark a stuck house with a sign instead of text
status: Done
assignee: []
created_date: '2026-12-21T08:51:45Z'
updated_date: '2026-12-21T10:20:26Z'
labels: []
dependencies:
  - STEP-70
documentation:
  - docs/design.md
ordinal: 66000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Every stuck house has a full sentence under it, and fields and chopped trees carry numbers, so the labels overlap once a few houses stand together. The core fun is to see that something is stuck and find out why: the map now only says that a house is stuck, and the panel says why when the player selects it. A house with no job is also marked, because it waits for the player. The wood left on a tree tile is no longer shown anywhere.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestStuckMarker: a house with a stall reason, including one with no job, gets the marker, and a working house gets none
- [x] #2 The map draws no words or numbers; the only sign is an exclamation mark at each stuck house, readable at the edges of the map
- [x] #3 A click on a field selects it, and the panel shows its harvests left
- [x] #4 textplay still prints every stall reason and the harvests left, which a player can reach with a click, and no longer prints the wood left on a tile
- [x] #5 docs/history.md no longer says that these texts stand on the map
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. sim: House.Stuck tells which houses get the sign; Select also takes a field; Status shows its harvests left
2. Window: drop the stall, harvest and wood texts, draw an exclamation mark on each stuck house, after the workers so that none covers it
3. textplay: drop the wood lines; the select command takes a field too
4. Update docs/history.md

Corrections found before the build:
- A household set to no job while its worker still carries a load has no stall reason until he delivers it. It waits for the player, so it gets the sign at once.
- A field wears out while it is selected. That clears the selection, so that a house built there later is not selected by itself.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The sign is a white exclamation mark on red inside the tile of the house, so it stays on the map at every edge and covers no neighbour. The colour of the house, which tells its job, shows at both sides.
textplay keeps printing the stall reason and the harvests of every house and field, because a player can reach each one with a click.
select X Y takes a field too. With nothing there it now says: no house or field is here.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The map draws no text. A stuck house, or one with no job, gets a red sign with an exclamation mark, and the panel says why when it is selected. A click on a field selects it and shows its harvests left. The wood left on a tile is no longer shown. Checked with go vet, go test, an unchanged go run ./balance and -picture images with stuck houses at all four map edges.
<!-- SECTION:FINAL_SUMMARY:END -->
