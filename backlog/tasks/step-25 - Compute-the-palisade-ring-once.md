---
id: STEP-25
title: Compute the palisade ring once
status: To Do
assignee: []
created_date: '2026-12-18T08:29:20Z'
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
- [ ] #1 TestPalisade: the same 12 land ring tiles are still walled tile by tile and water tiles are skipped
- [ ] #2 TestSpeed: the same world at every speed and paused frames change nothing
<!-- AC:END -->
