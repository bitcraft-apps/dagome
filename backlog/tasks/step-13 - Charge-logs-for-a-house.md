---
id: STEP-13
title: Charge logs for a house
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-17T19:02:59Z'
updated_date: '2026-12-18T08:59:07Z'
labels: []
dependencies:
  - STEP-12
ordinal: 14000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Placing houses is free, so logs have no use and expansion is no decision. Placing a house now costs 5 logs from the stronghold stock; with fewer than 5 logs it is refused and the screen says why. The price and the refusal rule are invented game rules, marked in docs/history.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestHouseCost: placing a house drops the stronghold stock by 5 and a placement with fewer than 5 logs is refused
- [x] #2 go run . refuses a house when the stock is below 5 and says why
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add a 5-log house cost in sim.PlaceHouse: check the stock, refuse with a reason below 5, and deduct on success.
2. Add TestHouseCost and update existing House tests for the cost.
3. Update docs/history.md (House, Stronghold, Logs) and mark the price and refusal rule as invented.
4. Run go vet ./... and go test ./..., then run the game to verify the refusal message on screen.
5. Run a fresh-context simplify pass, open a draft PR, review, watch CI, and close STEP-13 in the same commit.

6. After STEP-14: raise a palisade tile only if HouseCost logs stay in the stronghold, so the first house stays affordable.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Verified: TestHouseCost passes (placing a house drops the stronghold stock from 10 to 5; with 4 logs placement is refused and nothing is deducted or added). go vet ./... and go test ./... pass. Built and ran the game, clicked three grass tiles: the first two houses took the stock from 10 to 5 to 0, and the third placement was refused with 'not enough logs: a house costs 5 logs' on screen. docs/history.md marks the 5-log price and refusal rule as invented in the House section.

Merged main with STEP-14 and STEP-15. The palisade spent the 10 starting logs within 300 ticks, so a player without a house could never place one. The palisade now leaves 5 logs; TestPalisadeLeavesLogsForAHouse failed before the change and passes after it. In the running game 6 logs were left after 10 s, a house was then placed and the next one was refused on screen.

Merged main with STEP-16. Firewood now burns the stock below 5 even though the palisade keeps 5 logs: without a house the price is out of reach from tick 120. Keeping logs from the hearth is STEP-29, so TestPalisadeLeavesLogsForAHouse was removed here and its check moved to STEP-29 (TestFirstHouseAffordable). TestPalisade still covers the 5 logs that the palisade keeps. Checked again in the running game: a house took the stock from 10 to 5, firewood burnt 1, and the next placement was refused on screen.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Placing a house now costs 5 logs (HouseCost) from the stronghold stock; with fewer than 5 logs PlaceHouse refuses with a reason that main.go shows on screen. The palisade raises a tile only if 5 logs stay in the stronghold. TestHouseCost and TestPalisade cover both rules, and docs/history.md marks them as invented. The hearth still burns the stock to 0; STEP-29 makes it keep the price of a house and should follow directly.
<!-- SECTION:FINAL_SUMMARY:END -->
