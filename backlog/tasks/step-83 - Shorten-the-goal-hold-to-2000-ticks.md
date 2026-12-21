---
id: STEP-83
title: Shorten the goal hold to 2000 ticks
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-21T13:15:20Z'
updated_date: '2026-12-21T13:41:53Z'
labels: []
dependencies: []
ordinal: 78000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The 10800-tick (3-minute) goal hold is a passive countdown: in the 2026-12-21 playtest the ring finished at tick 32071 and the player waited with 8 fed households and rising grain until the win at 42871. The hold becomes one meal interval (2000 ticks = EatTicks): the ring must be complete and 4 households fed continuously for about 33 s, and a shortage or incomplete ring still resets it. The decision stays whether the food economy keeps 4 households fed through a meal, not whether to wait. Visible on the goal line as hold X/2000 ticks, with the existing reset notice when hunger clears a started hold. Balance on the current game with HarvestGrain 4: sensible 100% win (median 44922 ticks, 12m29s), late 95% (48681, 13m31s), woodcutters 100% (43318, 12m02s), fast 45% (29429, 8m10s), no dead ends. A shortage is seen on the fed and hold lines and fixed by adding a farmer or grain as now.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestShortGoalHold: a complete ring with 4 fed households wins after 2000 ticks, not 10800, and a shortage during the hold resets it to 0
- [x] #2 go run ./balance before and after is compared, shows no dead ends, and the report is in the PR
- [x] #3 docs/history.md Scenario goal states 4 households fed for 2000 ticks (about 33 s)
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Set GoalHoldTicks = EatTicks (2000) in sim/goal.go.
2. Add TestShortGoalHold: pins 2000 ticks, wins after 2000 not 10800, and a shortage mid-hold resets hold to 0 and needs a full hold again.
3. Update docs/history.md Scenario goal to record STEP-83 and 4 households fed for 2000 ticks (about 33 s).
4. Compare go run ./balance before and after, run go vet ./... and go test ./..., take a proof image, close STEP-83 in the code commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Validation: baseline on main had sensible 90% won median 53722 (14m55s), late 80% 55535 (15m26s), woodcutters 90% 48850 (13m34s), fast 45% 38564 (10m43s), no dead ends. Before the fix TestShortGoalHold failed with GoalHoldTicks = 10800, want 2000. After: go vet ./... and go test ./... pass; balance gives sensible 100% won median 44922 (12m29s), late 95% 48681 (13m31s), woodcutters 100% 43318 (12m02s), fast 45% 29429 (8m10s), no dead ends. Proof images: hold 999/2000 at tick 88520 and win at tick 89521 with hold 2000/2000.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Shortened the scenario goal hold from 10800 ticks to one meal interval, EatTicks (2000 ticks, about 33 s), so 4 fed households with a complete ring win after one meal instead of waiting 3 minutes. Added TestShortGoalHold pinning the hold to 2000 and checking a mid-hold shortage resets it to 0 and needs a full hold again; updated docs/history.md Scenario goal. go vet and go test pass; balance before/after compared with no dead ends: sensible 90% -> 100% won, late 80% -> 95%, woodcutters 90% -> 100%, fast unchanged 45%, all medians earlier as expected.
<!-- SECTION:FINAL_SUMMARY:END -->
