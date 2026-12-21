---
id: STEP-77
title: State the hold rule and when it resets
status: Done
assignee:
  - '@pi'
created_date: '2026-12-21T12:51:36Z'
updated_date: '2026-12-21T13:25:17Z'
labels: []
dependencies: []
ordinal: 72000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The screen shows hold X/10800 ticks and that the hold waits for the full palisade, but never says the hold needs both the full ring and 4 fed households at once and resets to 0 if either condition fails. The player had to guess whether fed households must stay fed continuously. The status should state that rule while the hold is waiting or running. Visible in the window panel and textplay.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestHoldRuleShown: the status states that the hold needs the full palisade and 4 fed households at once and resets if either condition fails
- [x] #2 docs/history.md matches the shown hold wording
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Replace the partial full-palisade line in sim.Status with a rule line stating the hold needs the full palisade and GoalHouseholds fed households at once and resets to 0 if either condition fails, shown while the game is not won.
2. Add TestHoldRuleShown for the waiting and running states, update the affected sim and textplay tests, and check the panel fits.
3. Update docs/history.md Scenario goal to match the shown wording.
4. Run go vet, go test, textplay/panel check and visual proof, then simplify, PR, review and CI.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Replaced the partial full-palisade line in sim.Status with the full hold rule shown whenever the game is not won. Added TestHoldRuleShown covering running, incomplete ring, too few fed and after-win states; updated TestGoalLineWaitsForRing, textplay TestScreen and docs/history.md wording. go vet ./... and go test -count=1 ./... pass. Panel proof images: /tmp/step77-waiting.png and /tmp/step77-running.png.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
sim.Status now shows 'the hold needs the full palisade and 4 fed households at once and resets to 0 if either condition fails' while the hold is waiting or running, shared by the window panel and textplay. Updated docs/history.md to match the shown wording and updated sim and textplay tests. go vet ./... and go test -count=1 ./... pass; window pictures confirm the panel shows the rule in the waiting and running states.
<!-- SECTION:FINAL_SUMMARY:END -->
