---
id: STEP-83
title: Shorten the goal hold to 2000 ticks
status: To Do
assignee: []
created_date: '2026-12-21T13:15:20Z'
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
- [ ] #1 TestShortGoalHold: a complete ring with 4 fed households wins after 2000 ticks, not 10800, and a shortage during the hold resets it to 0
- [ ] #2 go run ./balance before and after is compared, shows no dead ends, and the report is in the PR
- [ ] #3 docs/history.md Scenario goal states 4 households fed for 2000 ticks (about 33 s)
<!-- AC:END -->
