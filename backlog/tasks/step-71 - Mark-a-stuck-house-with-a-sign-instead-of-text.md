---
id: STEP-71
title: Mark a stuck house with a sign instead of text
status: To Do
assignee: []
created_date: '2026-12-21T08:51:45Z'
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
- [ ] #1 TestStuckMarker: a house with a stall reason, including one with no job, gets the marker, and a working house gets none
- [ ] #2 The map draws no words or numbers; the only sign is an exclamation mark at each stuck house, readable at the edges of the map
- [ ] #3 A click on a field selects it, and the panel shows its harvests left
- [ ] #4 textplay still prints every stall reason and the harvests left, which a player can reach with a click, and no longer prints the wood left on a tile
- [ ] #5 docs/history.md no longer says that these texts stand on the map
<!-- AC:END -->
