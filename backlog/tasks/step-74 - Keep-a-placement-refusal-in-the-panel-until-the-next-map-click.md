---
id: STEP-74
title: Keep a placement refusal in the panel until the next map click
status: Done
assignee: []
created_date: '2026-12-21T09:14:03Z'
updated_date: '2026-12-21T11:20:37Z'
labels: []
dependencies:
  - STEP-69
documentation:
  - docs/design.md
ordinal: 69000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A refused placement shows its reason for only 2 seconds. The reason now stands in the side panel, away from the map tile the player looks at, so it can be gone before the player reads it and the refusal looks like a click that did nothing. STEP-72 also shows refusals in the panel, while a building is picked, and does not say how long they stay.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestPlaceMessage: a refusal still shows after 10 seconds of frames, where today it is hidden after 2 seconds
- [x] #2 The next click on the map replaces or clears the refusal, also when that click selects a house or changes its job
- [x] #3 A click in the panel that does nothing keeps the refusal
- [x] #4 A refused command in a -picture run still shows its reason until a later command succeeds
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Remove the 2-second frame countdown; keep a refusal until the next action
2. Clear or replace the refusal on map clicks and on panel actions that do something, keep it on no-op panel clicks
3. Keep play() behavior for -picture runs and update docs/design.md
4. Update TestPlaceMessage and add coverage for map/panel clicks and -picture refusal persistence
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Removed the 2-second frame countdown; the refusal now stays in the panel until a map click or a panel action that changes state. A no-op panel click keeps it. Verified with go vet ./..., go test -count=1 ./..., and a -picture run showing 'tile 99,99 is outside the map' in the panel.

Review pass 1 fixes: TestPlaceMessage asserts the panel text after 10 seconds, and panel buttons that leave the state unchanged (same building, current speed, current job) keep the refusal.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A placement refusal now stays in the panel until the next click on the map or a panel action, instead of disappearing after 2 seconds. A click in the panel that does nothing keeps the reason, while selecting a house, changing a job, picking a building or changing speed clears it. Picture runs still show the refusal until a later command succeeds. TestPlaceMessage now runs 10 seconds of frames, new tests cover panel no-op clicks, map selections, job changes and picture runs, and docs/design.md describes the rule.
<!-- SECTION:FINAL_SUMMARY:END -->
