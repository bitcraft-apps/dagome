---
id: STEP-44
title: Show what the hearth and the palisade use
status: To Do
assignee: []
created_date: '2026-12-19T09:05:43Z'
labels: []
dependencies:
  - STEP-14
  - STEP-16
  - STEP-37
ordinal: 44000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Logs disappear and the screen never says where. The hearth burns 1 log every 120 ticks and the palisade takes 2 logs for each tile, but no text names either. In the agent playtest of milestone 1 the player lost about 8 logs in 1000 ticks with no woodcutter at work and blamed palisade upkeep, which does not exist. The screen now says whether the hearth burns or is out, and how many palisade tiles stand out of how many, so the player can tell what drains the stock. The goal of the scenario needs both, so the player also sees how far they are.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestHearthAndPalisadeStatus: the text says that the hearth burns while the stock is above the price of a house and that it is out at that price, and it counts the palisade tiles built and needed up to the full ring
- [ ] #2 The game window and textplay show the same status
<!-- AC:END -->
