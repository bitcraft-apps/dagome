---
id: STEP-26
title: Harden the palisade and woodcutter tests
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-18T08:29:22Z'
updated_date: '2026-12-20T18:50:49Z'
labels: []
dependencies:
  - STEP-14
  - STEP-47
ordinal: 27000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The palisade water test only checks that the water tile is not walled instead of asserting the exact land ring. The woodcutter tests prefill the palisade ring to stop it from spending logs, which nothing does by itself after STEP-47, so the prefill only hides what the tests depend on.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestPalisade: the water case asserts exactly the 11 land ring tiles
- [x] #2 TestWoodcutter and TestHaulLogs pass without prefilling the palisade ring
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Assert the exact 11-tile land ring in TestPalisade's water case.
2. Remove the palisade prefill from TestWoodcutter and TestHaulLogs.
3. Run go vet ./... and go test ./..., then close STEP-26.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
TestPalisade's water case now compares the built palisade to the 11 exact land ring tiles. Removed the palisade prefill from TestWoodcutter and TestHaulLogs; both still pass because no household is on duty.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
TestPalisade asserts the exact 11 land ring tiles in the water case, and TestWoodcutter and TestHaulLogs no longer prefill the palisade ring. go vet ./... and go test ./... pass.
<!-- SECTION:FINAL_SUMMARY:END -->
