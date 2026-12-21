---
id: STEP-69
title: Move the status and controls into a side panel
status: To Do
assignee: []
created_date: '2026-12-21T08:51:40Z'
labels: []
dependencies: []
documentation:
  - docs/design.md
ordinal: 64000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
With one house on the map the window already draws 14 lines of debug text over the terrain, and the owner finds the game hard to read. The Controls and HUD section of docs/design.md chose a fixed panel at the side of the map that covers no map tile, and the playtest it waited for is recorded. The stocks, palisade, goal, speed, controls and the latest message now stand in that panel. Clicks do the same as before. This first panel also shows whether ebitenui fits, before any button depends on it. The labels at houses, fields and trees stay until later steps.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestPanelLayout: the window is wider than the map, the panel starts at the right edge of the map or beyond, and a click in the panel places no house and no field
- [ ] #2 The panel shows logs, grain, palisade progress, the goal with its hold, and the speed; no status or controls text is drawn over the map
- [ ] #3 A placement refusal, a hold reset, a field renewal and the win are shown in the panel
- [ ] #4 All panel text fits inside the panel at its longest, including the hold reset and the win
- [ ] #5 FPS and TPS show only with -stress
- [ ] #6 A -picture image shows the panel, and textplay shows the same facts as the window
- [ ] #7 The implementation notes say whether ebitenui is used and why
<!-- AC:END -->
