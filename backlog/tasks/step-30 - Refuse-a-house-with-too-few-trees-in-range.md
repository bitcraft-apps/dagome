---
id: STEP-30
title: Refuse a house with too few trees in range
status: Done
assignee:
  - '@szymon'
created_date: '2026-12-18T08:55:22Z'
updated_date: '2026-12-18T11:16:45Z'
labels: []
dependencies:
  - STEP-13
  - STEP-17
ordinal: 31000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A woodcutter house can be placed where no forest is in reach. Its woodcutter stalls with "no trees" and never brings a log. If that is the first house, the stock is too low for a second one once a house costs 5 logs (STEP-13), no logs come in and only a restart helps. This is easy to hit: on the game map 1291 of 2713 valid tiles have no trees in range. A house whose only tree in range is partly chopped is the same trap, as it never brings in its own price. Since STEP-17 a household can also farm, and every new house starts as a woodcutter, so refusing every house without trees would keep farmhouses off open land. A farmer brings no logs, so a first house that farms is the same trap. A placement with less reachable wood in range than the price of a house is now refused only while no woodcutter household already on the map has that much reachable wood in range; it costs nothing and the screen says why. Wood that another house also uses still counts in full, so two houses can share too few trees. A house whose trees run out later still stalls as today. The refusal is an invented rule, marked in docs/history.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestPlaceHouseNeedsTrees: with no woodcutter household that has wood for the price of a house in range, a placement with less reachable wood in range than that price is refused with a reason, adds no house and leaves the log stock unchanged, while a tile with exactly that much wood in range is accepted
- [x] #2 TestFarmhouseOnOpenLand: with a woodcutter household that has that much wood in range, a house with no trees in range is accepted and can switch to farming
- [x] #3 TestWoodcutterRange: a house whose trees run out after placement still stalls with "no trees"
- [x] #4 go run . refuses a first house far from any forest and says why
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add Map.tilesInRange and World.woodInRange summing reachable Wood within WorkRange of a tile, and enforce the placement rule in PlaceHouse: refuse a new house with less wood than HouseCost in range only when no existing woodcutter household has at least HouseCost in range.
2. Add TestPlaceHouseNeedsTrees and TestFarmhouseOnOpenLand; update TestWoodcutterRange and existing fixtures for the new rule.
3. Update docs/history.md House section (in game and invented parts).
4. Run go vet ./..., go test ./..., and verify go run . refusal, then close STEP-30 in the same commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented the placement guard in sim/house.go with reachable wood check via existing pathfinding. go vet ./... and go test ./... pass. Verified the real game with go run .: clicking tile 21,42 (far from forest) showed 'not enough wood: a house needs 5 wood in range' and left the log stock unchanged (screenshot saved for PR visual proof).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Places now refuse a new house with less than 5 reachable wood within 6 tiles unless a woodcutter household already on the map has 5 reachable wood in range. This closes the first-house dead end while still allowing farmhouses on open land. Added TestPlaceHouseNeedsTrees and TestFarmhouseOnOpenLand, updated TestWoodcutterRange and fixtures, and marked the invented rule in docs/history.md. Verified with go vet ./..., go test ./..., and a live go run . refusal message.
<!-- SECTION:FINAL_SUMMARY:END -->
