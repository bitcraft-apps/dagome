---
id: STEP-53
title: Build a house with no job
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-20T20:44:05Z'
updated_date: '2026-12-20T20:47:36Z'
labels: []
dependencies: []
ordinal: 48000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Building a house commits its household to woodcutting at once, so the player never chooses its first job and an idle household is not a state the game shows. A new house now starts with no job: the household eats but produces nothing and the house shows no job. Clicking the house cycles no job, woodcutter, farmer, stronghold duty, no job, so a player can also unassign a household. A hungry idle household shows no grain until it eats again, and still counts as a possible woodcutter in the build refusal and DeadEnd. Textplay and the game show the new state, and docs/history.md is updated.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestNewHouseHasNoJob: a house built from 10 logs starts idle and brings in no logs over 450 ticks
- [x] #2 TestIdleHouseEats: an idle household eats 1 grain every 450 ticks, shows no grain when the granary is empty, and shows no job again after eating
- [x] #3 Clicking a house walks no job, woodcutter, farmer, stronghold duty, no job, and a load on the way or palisade logs still return as before
- [x] #4 An idle house counts as a possible woodcutter in house placement refusal and DeadEnd, so no reachable state locks the player out of logs
- [x] #5 The game window and textplay show an idle house as no job and the controls name the cycle starting at no job
- [x] #6 Scripted balance players assign a woodcutter after placing a house and go run ./balance reports no dead ends
- [x] #7 docs/history.md updates the House and Eating sections for the no-job start and idle eating
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Make NoJob the first HouseKind and zero value; a new house starts idle at home, shows no job, or no grain when hungry.
2. Cycle SwitchJob through no job, woodcutter, farmer, stronghold duty, no job, keeping carried loads and palisade logs returning.
3. Count every house, idle included, as a possible woodcutter in the house-placement wood refusal; DeadEnd already does.
4. Add headless tests for the idle start, idle eating and hunger, the cycle, and the dead-end guard; update existing tests and scripted balance players to assign a woodcutter explicitly.
5. Update main.go controls, textplay job names and map legend, and docs/history.md House and Eating.
6. Run go vet ./..., go test ./..., go run ./balance, textplay, and a go run . -picture check.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
NoJob is now the zero HouseKind; PlaceHouse adds an idle house with Stall no job and the worker stays home. work() and findWork() handle NoJob, and a hungry idle house shows no grain until feed clears it and findWork restores no job. SwitchJob cycles no job, woodcutter, farmer, duty, no job while still returning carried loads and palisade logs. PlaceHouse's wood refusal now counts any household, idle or not; DeadEnd already counted every house. main.go controls, textplay help, job names and map legend (n for no job) are updated; textplay hides the duplicate stall when it equals the job name.

New tests: TestNewHouseHasNoJob (failed on the base commit before the change), TestIdleHouseEats, TestJobCycle, TestIdleHouseCountsAsWoodcutter. Existing tests and balance scripted players assign jobs from no job now; TestFarmhouseOnOpenLand checks a household of another job unlocks open land. Verified go vet ./..., go test ./..., go run ./balance unchanged from base (sensible 100% 2421, late 100% 7461, woodcutters 90% 2142, fast 55% 2115, no dead ends), textplay output and a go run . -picture check showing an idle house with no job.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A new house now starts with no job and its household stays home, still eats and shows no job (or no grain when hungry). Clicking a house cycles no job, woodcutter, farmer, stronghold duty, no job; any household counts as a possible woodcutter in house placement and DeadEnd. Updated window controls, textplay, docs/history.md and the tests. Verified with go vet ./..., go test ./..., go run ./balance (no dead ends, unchanged from base), textplay and a window picture.
<!-- SECTION:FINAL_SUMMARY:END -->
