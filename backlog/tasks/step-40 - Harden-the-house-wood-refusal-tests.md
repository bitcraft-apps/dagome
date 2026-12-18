---
id: STEP-40
title: Harden the house wood refusal tests
status: To Do
assignee: []
created_date: '2026-12-18T11:28:41Z'
labels: []
dependencies:
  - STEP-30
ordinal: 40000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The STEP-30 wood refusal tests only cover 0 wood in range and exactly 5 wood in range. A placement beside partly used trees, a forest tile cut off by water, a farmer household with wood in range, and the refusal reaching the screen can regress without a failing headless test. Cover those cases so the house wood refusal rule cannot drift unnoticed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestPlaceHouseNeedsTrees: a tile with 1 to 4 reachable wood and a tile whose only forest in range is cut off by water are both refused with no house added and logs unchanged
- [ ] #2 TestFarmhouseOnOpenLand: a farmer household with enough wood in range does not unlock a house on open land
- [ ] #3 TestPlaceMessage: the wood refusal reaches the game message and says why
<!-- AC:END -->
