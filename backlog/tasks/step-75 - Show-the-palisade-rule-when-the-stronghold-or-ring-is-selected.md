---
id: STEP-75
title: Show the palisade rule when the stronghold or ring is selected
status: Done
assignee: []
created_date: '2026-12-21T12:51:30Z'
updated_date: '2026-12-21T13:19:41Z'
labels: []
dependencies: []
ordinal: 70000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A new player cannot discover from the screen how the palisade is built: selecting the stronghold says no house or field is there, the palisade line shows only count and cost, and the duty rule appears only after a house has been given duty. Selecting the stronghold or a ring tile should show the palisade progress, whether the tile is gate or wall, and the duty rule: a household on duty takes 2 logs per tile and raises the ring, and a raised tile clears any forest on it and loses that wood. The job help should say that duty builds the palisade and any house can take it. This shows in the window panel and in textplay.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestSelectShowsPalisadeRule: selecting the stronghold or a ring tile shows the palisade progress, the gate or wall role of the tile and the duty rule
- [x] #2 The duty rule names the 2-log tile cost and that raising a tile clears and loses any forest on it
- [x] #3 The job help says that duty builds the palisade and any house can take it
- [x] #4 docs/history.md matches the shown palisade and duty wording
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. sim: Select also takes the stronghold and any ring tile, raised or not; Status describes them
2. sim: one duty rule for a house on duty, the stronghold and a ring tile; the textplay job help shares its first sentence
3. Window: the selection frame covers the whole stronghold
4. Update docs/history.md and docs/design.md

Choices made before the build:
- The palisade count is always on screen, so the test looks at the text after "selected", which has its own count.
- The window has no help screen (docs/design.md), so there the job help is the duty rule in the panel.
- A water tile beside the stronghold is not part of the ring and cannot be selected.
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Selecting the stronghold or a palisade ring tile shows how many palisade tiles are raised, the gate or wall role of the tile and the duty rule, in the window and in textplay. A house on duty shows the same rule, and the textplay job help says that duty builds the palisade and any house can take it. Checked with go vet, go test and two -picture runs.
<!-- SECTION:FINAL_SUMMARY:END -->
