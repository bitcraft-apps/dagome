---
id: STEP-72
title: Build houses and fields with panel buttons
status: To Do
assignee: []
created_date: '2026-12-21T08:51:47Z'
labels: []
dependencies:
  - STEP-71
documentation:
  - docs/design.md
ordinal: 67000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Any click on empty land spends logs on a house, and only a permanent help text tells the player that a right click places a field. The owner chose Warcraft 2 controls: pick a building in the panel, then click the map. The price and the placement rules show only while that building is picked, so the permanent controls text can go.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestBuildMode: a left click on empty land builds nothing until House or Field is picked, then places that one thing and leaves build mode
- [ ] #2 A refused placement shows its reason in the panel and stays in build mode
- [ ] #3 Right click or Esc cancels build mode and places nothing
- [ ] #4 While House is picked the panel shows its price in logs, and while Field is picked it shows how farmers use and renew fields
- [ ] #5 The speed can be set with panel buttons as well as with Space, 1, 2 and 3
- [ ] #6 The permanent controls text is gone, and the textplay help still explains its own commands
<!-- AC:END -->
