---
id: STEP-31
title: Let one farmer work a field at a time
status: Done
assignee:
  - '@szymon'
created_date: '2026-12-18T09:30:58Z'
updated_date: '2026-12-18T11:40:12Z'
labels: []
dependencies:
  - STEP-17
ordinal: 32000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Every farmer works the field nearest to his house, so neighbouring farmers crowd onto one field while other fields lie idle. Each of them brings in a full harvest, so the field wears out sooner, and work on a harvest that another farmer takes first is lost: four farmers wore a field out in 616 ticks, one in 1936, for the same 15 grain. A field now has one farmer at a time and the others go to the next nearest free field; a farmer with no free field stalls with "no field". This sets how much grain comes in, so it should land before STEP-18. The one-farmer rule is invented, marked in docs/history.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestFarmersSpreadOverFields: two farmer households with two fields work different fields, and with one field the second house reports "no field"
- [x] #2 A field is free for another farmer once its farmer's household switches to woodcutting
- [x] #3 go run . shows two farmer households working two different fields
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Claim fields by farmer households from Worker.Target and skip fields claimed by another farmer in nearestField.
2. Add TestFarmersSpreadOverFields covering two fields, one field, and a field freed after a job switch; update docs/history.md Field section to mark the one-farmer rule as invented.
3. Run go vet ./..., go test ./..., verify live go run . with two farmers on two fields, then close STEP-31 in the same commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Fields are claimed by scanning farmer households' Worker.Target in nearestField, so other farmers skip them and stall with 'no field' when none is free. Updated docs/history.md to mark the one-farmer rule as invented. go vet ./... and go test -count=1 ./... pass; live go run . on seed 1 showed two farmer households working two different fields (logs 0, grain 0).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Fields now have one farmer at a time: a farmer household claims its nearest free field, other farmers take the next nearest free field or stall with 'no field', and switching the household to woodcutting frees its field. Added TestFarmersSpreadOverFields and documented the invented one-farmer rule in docs/history.md. Verified with go vet ./..., go test -count=1 ./..., and a live go run . check.
<!-- SECTION:FINAL_SUMMARY:END -->
