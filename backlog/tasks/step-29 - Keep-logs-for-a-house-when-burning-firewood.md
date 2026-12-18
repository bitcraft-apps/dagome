---
id: STEP-29
title: Keep logs for a house when burning firewood
status: Done
assignee: []
created_date: '2026-12-18T08:55:21Z'
updated_date: '2026-12-18T09:18:28Z'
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
- [x] #1 TestFirstHouseAffordable: on the game map, after 2000 ticks without a house, the first house can still be placed
- [x] #2 TestFirewood: the stock drops by 1 every 60 ticks and stops at the price of a house instead of 0
- [x] #3 go run . shows the log stock stop at 5 when no house is placed, and a house can then be placed
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Stop burnFirewood at HouseCost logs instead of 0.
2. Add TestFirstHouseAffordable, update TestFirewood and the tests that counted firewood below HouseCost.
3. Update docs/history.md (Stronghold, Logs, Firewood).
4. Run go vet and go test, check the running game, close STEP-29 in the same commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Both new assertions failed before the change and pass after it. Ran the game in a temporary build that saves screenshots and calls PlaceHouse at frame 2002: the stock falls from 10 to 5, stays at 5 until frame 2000, and the house takes it to 0. Visual proof: https://files.catbox.moe/l5ybjk.png
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The hearth goes out when only the price of a house (HouseCost, 5 logs) is left, instead of at 0, so a player who waits can still place the first house. Added TestFirstHouseAffordable, updated TestFirewood and the woodcutter, haul and palisade tests that counted on firewood below 5 logs, and updated docs/history.md with the kept logs marked as invented. go vet ./... and go test ./... pass. The burn rate stays with STEP-28 and the carried firewood timer with STEP-27.
<!-- SECTION:FINAL_SUMMARY:END -->
