---
id: STEP-42
title: Let a player with spare logs build on open land
status: To Do
assignee: []
created_date: '2026-12-19T09:05:40Z'
labels: []
dependencies:
  - STEP-30
ordinal: 42000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A player with plenty of logs is refused a house for a misleading reason. With 1179 logs a house on open land gives "not enough wood: a house needs 5 wood in range" once no woodcutter household has 5 wood left in range, and once the wood of the map is gone no house can be built anywhere. The refusal (STEP-30) exists to stop a player from spending the last logs on a house that brings none in, but it does not look at the stock. A house on a tile with too little wood in range is now refused only when paying for it would leave less than the price of another house and no woodcutter household has enough wood in range. The player can then choose farmland far from the trees and still keeps the logs for a woodcutter. With the 10 starting logs the first house may stand on open land, and the second must then be near trees. STEP-40 hardens the same refusal: its refusal cases hold only with less than 10 logs in stock. Found in the agent playtest of milestone 1.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestRichPlayerBuildsOnOpenLand: with no woodcutter household that has wood in range, a house on open land is accepted with 10 logs and refused with a reason, no new house and unchanged logs with 9
- [ ] #2 TestOpenLandRecovery: after a first house on open land, the palisade and the hearth leave enough logs for a house near trees, and its woodcutter brings logs in
- [ ] #3 The House section of docs/history.md describes the changed rule and marks it as invented
<!-- AC:END -->
