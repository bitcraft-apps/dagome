---
id: STEP-61
title: Keep the win once the scenario goal is met
status: To Do
assignee: []
created_date: '2026-12-21T06:41:54Z'
labels: []
dependencies: []
ordinal: 56000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The agent playtest of 2026-12-20 won at about tick 51300, then let grain run out at about tick 83100: the win line vanished and the hold dropped to 0/10800 with no warning. docs/design.md says the player can keep building after the goal is met, but STEP-56 made any hungry household clear the win. Once the goal holds for GoalHoldTicks the win stays, and the screen says at which tick it was won; the live goal line keeps showing the fed count and hold so the player still sees the economy. Design review: in scope (the goal); it removes a penalty for experimenting after the win and adds no rule; no new bottleneck, recovery is unchanged; only the hold and win state change, and the first win time in the balance report stays the same.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestWinStays: after the world wins, emptying the granary until a household is hungry leaves Won() true and the screen still shows the win with its tick
- [ ] #2 Before the win, a hungry household or an incomplete ring still resets the hold as now
- [ ] #3 docs/history.md and docs/design.md describe the kept win; go run ./balance shows the same win times
<!-- AC:END -->
