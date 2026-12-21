---
id: STEP-81
title: Show what a selected woodcutter is doing and how long a chop takes
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-21T12:51:49Z'
updated_date: '2026-12-21T13:27:09Z'
labels: []
dependencies: []
ordinal: 76000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Early waits of 100 to 300 ticks looked like nothing was happening: the worker stood on a forest tile and the selected house said only woodcutter. A selected woodcutter should show his current activity, such as walking to wood, chopping, or carrying a log, and the woodcutter rule should name the 480-tick chop time. This shows in the window panel and textplay.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestSelectedWoodcutterShowsActivity: a selected woodcutter names walking, chopping or carrying as his current activity
- [x] #2 The woodcutter rule names the 480-tick chop time
- [x] #3 docs/history.md matches the shown activity and chop wording
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add a woodcutter activity line to World.Status when a woodcutter house is selected and not stalled: now: walking to wood, now: chopping or now: carrying a log.
2. Name the 480-tick chop time in the woodcutter rule.
3. Add TestSelectedWoodcutterShowsActivity covering walking, chopping, carrying and the rule wording.
4. Update docs/history.md Woods to match the shown activity and chop wording.
5. Run go vet and go test, then proof picture and textplay check.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Verification: go vet ./... and go test ./... pass; TestSelectedWoodcutterShowsActivity passes and checks now: walking to wood, now: chopping, now: carrying a log and the rule text 'a chop takes 480 ticks'. textplay selection shows the same status lines at ticks 60, 400 and 900; proof image saved at wait 400 shows 'now: chopping' in the panel. docs/history.md Woods now records the activity wording and the chop wording.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Selected woodcutters now show their current activity in the panel and textplay: walking to wood, chopping or carrying a log. The woodcutter rule names the 480-tick chop time, and docs/history.md matches the shown activity and chop wording. Added TestSelectedWoodcutterShowsActivity; go vet and go test pass.
<!-- SECTION:FINAL_SUMMARY:END -->
