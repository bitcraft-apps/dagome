---
id: STEP-61
title: Keep the win once the scenario goal is met
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-21T06:41:54Z'
updated_date: '2026-12-21T07:21:28Z'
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
- [x] #1 TestWinStays: after the world wins, emptying the granary until a household is hungry leaves Won() true and the screen still shows the win with its tick
- [x] #2 Before the win, a hungry household or an incomplete ring still resets the hold as now
- [x] #3 docs/history.md and docs/design.md describe the kept win; go run ./balance shows the same win times
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Record the tick of the first win in World; Won() reports it and updateGoal only resets the hold.
2. Show the win with its tick in Status, in words that stay true when a household goes hungry later.
3. Add TestWinStays, and TestHoldResetsBeforeWin for the resets before the win, which only had checks after a win.
4. Update docs/history.md and docs/design.md; compare go run ./balance before and after.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Validated: Won() was hold == GoalHoldTicks, so any reset dropped the win. The old win line said the households stay fed, which is false after a shortage, so it is reworded.
TestWinStays fails on the old rule. A window picture and textplay with the same script show the win at tick 98321 still on screen at tick 165000 with 0 households fed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The first win is kept: World records its tick, Won() stays true, and the window and textplay show the line win: goal met at tick N; you can keep building. The goal line still shows the live fed count and hold. Before the win a shortage or an incomplete ring resets the hold as before. go vet ./... and go test ./... pass and the go run ./balance report is unchanged.
<!-- SECTION:FINAL_SUMMARY:END -->
