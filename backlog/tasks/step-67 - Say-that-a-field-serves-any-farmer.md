---
id: STEP-67
title: Say that a field serves any farmer
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-21T06:42:09Z'
updated_date: '2026-12-21T08:49:30Z'
labels: []
dependencies: []
ordinal: 62000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In the agent playtest a field placed for a house that was never built was taken by another farmer with no notice, and the player thought it had been stolen. Fields belong to no house: each farmer works the nearest free field. The stall "no field: place a field for this farmer" suggests otherwise and now says that no free field is left.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestNoFreeFieldStall: a farmer with every field taken shows a stall saying no free field is left and that any farmer works any field
- [x] #2 docs/history.md stall wording is updated
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Keep the farmer stall text in one constant in sim/field.go and say that no free field is left, to place one, and that any farmer works any field
2. Add TestNoFreeFieldStall and point the tests that repeat the old text at the constant
3. Update the stall wording in the Field section of docs/history.md
4. Check the picture of the window and the textplay output
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The stall also asks the player to place a field, because a farmer who never had one does not till his own. The tests share the constant noFreeField, so TestFarmersSharePlacedFields, which checks that the stall is absent, cannot pass on outdated wording. Only TestNoFreeFieldStall and the textplay test repeat the literal text. The same commands in the window (-picture) and in textplay show the stall, and go run ./balance prints the same report as on main.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A farmer with no free field now shows: no free field left: place one; any farmer works any field. Only the text changes. TestNoFreeFieldStall fails with the old wording; go vet ./... and go test ./... pass. The Field section of docs/history.md quotes the new text.
<!-- SECTION:FINAL_SUMMARY:END -->
