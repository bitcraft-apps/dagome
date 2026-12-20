---
id: STEP-52
title: Slow visible work and eating to a readable pace
status: To Do
assignee: []
created_date: '2026-12-20T20:37:35Z'
labels: []
dependencies:
  - STEP-51
ordinal: 49000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
At 1x a worker crosses a tile in 0.067 s, chops one log in 1 s and raises one palisade tile in 1 s, while the sensible scripted player finishes the whole ring in 40 s. The player cannot read who is walking, chopping or building. Slow visible work to a readable pace: walk one tile in 90 ticks (1.5 s), chop one log in 480 ticks (8 s), raise one palisade tile in 600 ticks (10 s), harvest a field in 1800 ticks (30 s), and let a household eat one grain every 1350 ticks (22.5 s) so the food economy keeps working with the slower trips. With the old 10 starting grain, three woodcutter households now starve before they can save for the ring, so the woodcutters balance player also builds a farmer; update the player description in docs/design.md and the invented rates in docs/history.md (House, Woods, Stronghold duty, Granary, Field, Grain and Eating). The player sees workers and households moving and working at a readable pace, the sensible player still finishes the ring, and no scripted player hits a dead end.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestReadablePace: walking one tile takes 90 ticks, chopping a log 480, raising a palisade tile 600, harvesting a field 1800 and eating one grain 1350, checked one tick before and at each duration
- [ ] #2 `TestWoodcutter`: with the house at 2,2, the near tree at 5,3 and the stronghold at 6,6, the first log reaches the stronghold on tick 1200, not on tick 1199
- [ ] #3 `go run ./balance`: sensible finishes 100% of rings with median 47822 ticks (13.3 minutes at 1x), woodcutters finishes 100% with median 36535 ticks, and no scripted player hits a dead end
- [ ] #4 `docs/history.md` states the new tick and second durations for the changed elements, and `docs/design.md` describes the woodcutters player with a farmer
<!-- AC:END -->
