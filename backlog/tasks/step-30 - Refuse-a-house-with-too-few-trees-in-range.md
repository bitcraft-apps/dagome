---
id: STEP-30
title: Refuse a house with too few trees in range
status: To Do
assignee: []
created_date: '2026-12-18T08:55:22Z'
updated_date: '2026-12-18T09:31:16Z'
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
- [ ] #1 TestPlaceHouseNeedsTrees: with no woodcutter household that has wood for the price of a house in range, a placement with less reachable wood in range than that price is refused with a reason, adds no house and leaves the log stock unchanged, while a tile with exactly that much wood in range is accepted
- [ ] #2 TestFarmhouseOnOpenLand: with a woodcutter household that has that much wood in range, a house with no trees in range is accepted and can switch to farming
- [ ] #3 TestWoodcutterRange: a house whose trees run out after placement still stalls with "no trees"
- [ ] #4 go run . refuses a first house far from any forest and says why
<!-- AC:END -->
