---
id: STEP-75
title: Show the palisade rule when the stronghold or ring is selected
status: To Do
assignee: []
created_date: '2026-12-21T12:51:30Z'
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
- [ ] #1 TestSelectShowsPalisadeRule: selecting the stronghold or a ring tile shows the palisade progress, the gate or wall role of the tile and the duty rule
- [ ] #2 The duty rule names the 2-log tile cost and that raising a tile clears and loses any forest on it
- [ ] #3 The job help says that duty builds the palisade and any house can take it
- [ ] #4 docs/history.md matches the shown palisade and duty wording
<!-- AC:END -->
