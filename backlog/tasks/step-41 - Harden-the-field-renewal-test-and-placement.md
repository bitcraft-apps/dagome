---
id: STEP-41
title: Harden the field renewal test and placement
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-18T11:56:20Z'
updated_date: '2026-12-20T18:52:31Z'
labels: []
dependencies:
  - STEP-34
references:
  - https://github.com/bitcraft-apps/dagome/pull/49
ordinal: 41000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Review leftovers from STEP-34 (PR #49). TestFarmerRenewsField requires at least 10 renewals in 20000 ticks, landing only about 308 ticks before the limit, so a change to harvest or travel timing can fail the test without any behavior regression. The renewal path also discards its field-placement error after the tile was already checked free. Make the renewal test tolerant of timing changes while still proving repeated renewals, and make renewal placement handle its error explicitly instead of dropping it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestFarmerRenewsField: the renewal-count threshold keeps a wider margin below 20000 ticks and still requires repeated renewals and continuous harvests
- [x] #2 Field renewal placement handles any placement error explicitly instead of discarding it
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Lower the renewal threshold to 8 with harvest counting and a grain margin that tolerates timing changes.
2. Check PlaceField's error in renewField explicitly instead of discarding it.
3. Run go vet ./... and go test ./..., then close STEP-41.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
TestFarmerRenewsField now requires 8 renewals (8th around tick 15756, leaving about 4244 ticks of margin) plus at least 24 harvests and 40 grain. renewField now checks PlaceField's error and records the reason in h.Stall instead of discarding it.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The field renewal test lowered its threshold to 8 renewals with wider timing margin while counting harvests and checking delivered grain. Renewal placement now handles any PlaceField error explicitly. go vet ./... and go test ./... pass.
<!-- SECTION:FINAL_SUMMARY:END -->
