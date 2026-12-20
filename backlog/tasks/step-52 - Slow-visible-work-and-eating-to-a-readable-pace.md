---
id: STEP-52
title: Slow visible work and eating to a readable pace
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-20T20:37:35Z'
updated_date: '2026-12-20T21:18:00Z'
labels: []
dependencies:
  - STEP-51
ordinal: 49000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
At 1x a worker crosses a tile in 0.067 s, chops one log in 1 s and raises one palisade tile in 1 s, while the sensible scripted player finishes the whole ring in 40 s. The player cannot read who is walking, chopping or building. Slow visible work to a readable pace: walk one tile in 90 ticks (1.5 s), chop one log in 480 ticks (8 s), raise one palisade tile in 600 ticks (10 s), harvest a field in 1800 ticks (30 s), and let a household eat one grain every 2000 ticks (about 33 s) so one nearby farmer still feeds three households with the slower trips. With the old 10 starting grain, three woodcutter households now starve before they can save for the ring, so the woodcutters balance player also builds a farmer; update the player description in docs/design.md and the invented rates in docs/history.md (House, Woods, Stronghold duty, Granary, Field, Grain and Eating). The player sees workers and households moving and working at a readable pace, the sensible player finishes the ring on 100% of maps within the 25-minute report, and no scripted player hits a dead end.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestReadablePace: walking one tile takes 90 ticks, chopping a log 480, raising a palisade tile 600, harvesting a field 1800 and eating one grain 2000, checked one tick before and at each duration
- [x] #2 `TestWoodcutter`: with the house at 2,2, the near tree at 5,3 and the stronghold at 6,6, the first log reaches the stronghold on tick 1200, not on tick 1199
- [x] #3 `go run ./balance`: sensible 100% median 38496 ticks (10m42s), late 100% median 43536 (12m06s), woodcutters 100% median 35291 (9m48s), fast 50% median 26051 (7m14s), and no scripted player hits a dead end
- [x] #4 `docs/history.md` states the new tick and second durations for the changed elements, and `docs/design.md` describes the woodcutters player with a farmer
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Set TicksPerTile=90, ChopTicks=480, PalisadeTicks=600, HarvestTicks=1800 and EatTicks=2000.
2. Add TestReadablePace and update TestWoodcutter plus timing-coupled tests for the new durations.
3. Update the woodcutters balance player to build a farmer and adjust balance expectations; confirm no dead ends and the 90000-tick report.
4. Update docs/history.md rates and docs/design.md woodcutters player.
5. Run go vet ./..., go test ./..., go run ./balance, and capture visual proof.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Validation found EatTicks 1350 broke STEP-18 TestOneFarmerFeedsThree (hunger at tick 16200); 1500 passed 20k but failed over 90k; user chose 2000 ticks (~33 s) so one nearby farmer still feeds three. Set TicksPerTile=90, ChopTicks=480, PalisadeTicks=600, HarvestTicks=1800, EatTicks=2000; updated woodcutters balance player to cutter,cutter,farmer; adapted timing-coupled tests and added sim/pace_test.go. Fresh pi simplify pass tightened tests with tickUntil and re-wrapped docs. Verified: go vet ./...; go test -count=1 ./...; go run ./balance matches AC3; TestReadablePace and TestWoodcutter pass; proof image /tmp/step52-proof.png.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Visible worker and household durations now run at a readable pace: walk 90 ticks (1.5 s), chop 480 (8 s), palisade 600 (10 s), harvest 1800 (30 s), and eat every 2000 ticks (about 33 s). Added TestReadablePace, pinned the first log at tick 1200 in TestWoodcutter, updated timing-coupled tests, the woodcutters balance player (now includes a farmer), docs/history.md and docs/design.md. Balance: sensible 100% median 38496 ticks, late 100% 43536, woodcutters 100% 35291, fast 50% 26051, no dead ends. go vet ./..., go test ./... and go run ./balance pass.
<!-- SECTION:FINAL_SUMMARY:END -->
