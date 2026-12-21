---
id: STEP-85
title: Show the wood left in a woodcutter's range
status: To Do
assignee: []
created_date: '2026-12-21T13:15:39Z'
labels: []
dependencies: []
ordinal: 80000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In the 2026-12-21 playtest, seed 2 woodcutters exhausted their 6-tile forest without warning and the player read it as a dead end. Seed 2 is not a reachable dead end: it has 4005 wood, 0 within Chebyshev 6 of the stronghold but 40 within Manhattan 6 of tile 31,34; after local exhaustion the player still has 11 logs and 3959 wood remains, and the existing placement guard plus free job changes let a household recover by building near remaining forest. The gap is visibility: the screen never shows how much wood lies within the woodcutter's 6-tile range, so exhaustion is a surprise. A selected woodcutter now shows the wood left in range as a small whole number, dropping as it is chopped, so the shortage is visible before the stall. No destroy or move house, forest regrowth, new range rule or palisade-clearing change is added. Decision: where to place a woodcutter and when to switch his job or build nearer other wood before he runs out.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestWoodcutterShowsWoodLeftInRange: selecting a woodcutter shows the wood left within 6 tiles (40 on seed 2 at house 31,34) and the number drops after a chop
- [ ] #2 TestSeed2WoodDepletionRecovery: after local reachable wood on seed 2 is exhausted, changing the household job and building a house near remaining forest gets logs again while DeadEnd stays false
- [ ] #3 docs/history.md Woods states the selected woodcutter shows the wood left within the 6-tile range
<!-- AC:END -->
