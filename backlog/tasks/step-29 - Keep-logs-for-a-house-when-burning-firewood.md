---
id: STEP-29
title: Keep logs for a house when burning firewood
status: To Do
assignee: []
created_date: '2026-12-18T08:55:21Z'
labels: []
dependencies:
  - STEP-13
  - STEP-16
ordinal: 30000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The hearth burns the stock down to 0, and without a woodcutter no logs come in. Once a house costs 5 logs (STEP-13), a player who waits a few seconds before placing the first house can never afford one, and only a restart helps. One house does not help either: the hearth burns logs faster than one woodcutter brings them, so in a 20000-tick simulation the stock never reached 5 again. The hearth now goes out when only the price of a house is left, as the palisade already leaves that much, so the player can always expand out of a shortage. This replaces the stop at 0 from STEP-16; the kept logs are an invented rule, marked in docs/history.md. The burn rate and finishing the palisade with one woodcutter stay with STEP-28. Until this step lands, STEP-13 makes the game a dead end for a player who waits, so it should follow STEP-13 directly.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestFirstHouseAffordable: on the game map, after 2000 ticks without a house, the first house can still be placed
- [ ] #2 TestFirewood: the stock drops by 1 every 60 ticks and stops at the price of a house instead of 0
- [ ] #3 go run . shows the log stock stop at 5 when no house is placed, and a house can then be placed
<!-- AC:END -->
