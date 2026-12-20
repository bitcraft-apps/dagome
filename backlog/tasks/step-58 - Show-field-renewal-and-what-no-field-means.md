---
id: STEP-58
title: Show field renewal and what no field means
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-20T21:29:53Z'
updated_date: '2026-12-20T21:52:37Z'
labels: []
dependencies: []
ordinal: 53000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Playtest finding: after three harvests a field silently moved to another tile and the screen never explained why; farmers without a field showed only no field and the player assumed fields were a terrain upgrade. The screen now says when a field wears out and where the new field was tilled, keeps that notice visible on the following screen after a wait, and tells the player to place a field for a farmer that has none. The help or field status states that each farmer works one placed field and that worn-out fields renew automatically.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestFieldRenewalNotice: after the third harvest the screen names the worn field tile and the tile of the new field, and the notice is still shown after a wait that crosses the renewal
- [x] #2 A farmer with no field shows "no field: place a field for this farmer"
- [x] #3 The screen states that each farmer works one placed field and worn-out fields renew automatically
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
Add a field renewal notice to sim.World and show it in Status; change the farmer stall message and add the field rule to window controls and textplay help; add TestFieldRenewalNotice and update affected tests and docs/history.md.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented field renewal notice on World and Status, changed farmer stall to 'no field: place a field for this farmer', added field rule to window controls and textplay help, and updated docs/history.md. Added TestFieldRenewalNotice and updated existing tests; go vet ./..., go test ./..., and go run ./balance pass.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The screen now announces when a field wears out and where the new field was tilled, keeps the notice after a wait, explains the one-field rule and automatic renewal in help/controls, and tells the player to place a field for a farmer with none. Verified with TestFieldRenewalNotice, updated existing tests, go vet, go test, balance, textplay, and a window picture.
<!-- SECTION:FINAL_SUMMARY:END -->
