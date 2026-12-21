---
id: STEP-76
title: Say that a hungry farmer keeps working and changing jobs is free
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-21T12:51:33Z'
updated_date: '2026-12-21T13:23:43Z'
labels: []
dependencies: []
ordinal: 71000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
With grain at 0 the screen says households are idle with no grain and a selected duty house says no grain, which reads as a dead end. The rules let the player recover: a hungry farmer household keeps working, and changing an existing house job costs no logs. When grain is 0, the status and the selected-house panel should name that path back, and the farmer rule should say it keeps working while hungry. This shows in the window panel and in textplay.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestGrainZeroRecoveryRule: with grain at 0 the status names that a farmer household keeps working and switching a house to farmer is free
- [x] #2 The farmer rule says a hungry farmer household keeps working
- [x] #3 docs/history.md matches the shown recovery wording
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add the shared recovery wording in sim and show it in the status and selected-house panel when grain is 0
2. Extend the farmer rule to say a hungry farmer household keeps working
3. Add TestGrainZeroRecoveryRule plus a textplay check
4. Update docs/history.md Eating and Field wording
5. Check textplay and the window picture, then run go vet and go test
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Shown recovery wording: "a hungry farmer household keeps working; switching a house to farmer is free". It lives in constants in sim/eating.go shared by World.Status (both the status and the selected-house panel) and by the farmer rule. Verified in textplay and with go run . -picture against grain 0 and a selected duty house.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
When grain is 0, the status and the selected-house panel now say "a hungry farmer household keeps working; switching a house to farmer is free". The farmer rule also says a hungry farmer household keeps working, and docs/history.md quotes the recovery wording. TestGrainZeroRecoveryRule and TestGrainZeroRecoveryOnScreen fail on the old wording and pass now; go vet ./... and go test ./... pass.
<!-- SECTION:FINAL_SUMMARY:END -->
