---
id: STEP-30
title: Refuse a house with no trees in range
status: To Do
assignee: []
created_date: '2026-12-18T08:55:22Z'
labels: []
dependencies:
  - STEP-13
ordinal: 31000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A woodcutter house can be placed where no forest is in reach. Its woodcutter stalls with "no trees" and never brings a log. If that is the first house, the stock is too low for a second one once a house costs 5 logs (STEP-13), no logs come in and only a restart helps. This is easy to hit: on the game map 1291 of 2713 valid tiles have no trees in range. Such a placement is now refused, costs nothing and the screen says why. A house whose trees run out later still stalls as today. The refusal is an invented rule, marked in docs/history.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestPlaceHouseNeedsTrees: a placement with no reachable wood in range is refused with a reason, adds no house and leaves the log stock unchanged, while a tile with wood in range is accepted
- [ ] #2 TestWoodcutterRange: a house whose trees run out after placement still stalls with "no trees"
- [ ] #3 go run . refuses a house far from any forest and says why
<!-- AC:END -->
