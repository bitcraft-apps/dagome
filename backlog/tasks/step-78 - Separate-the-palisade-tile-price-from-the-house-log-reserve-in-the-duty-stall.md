---
id: STEP-78
title: Separate the palisade tile price from the house log reserve in the duty stall
status: Done
assignee: []
created_date: '2026-12-21T12:51:39Z'
updated_date: '2026-12-21T13:23:49Z'
labels: []
dependencies: []
ordinal: 73000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The duty stall reads needs 7 logs in stock: 5 kept for a house while the palisade line says 2 logs each, so 7 looks like the price of one tile. The stall should name the 2 logs for the next tile and the 5 logs kept for a house separately, so the player sees why 7 is the threshold and what building a house costs. Visible in the window panel and textplay.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestDutyStallNamesTilePrice: with 6 logs in stock a duty stall names the 2 logs for the next tile and the 5 kept for a house separately
- [x] #2 The window and textplay show the same stall text
- [x] #3 docs/history.md matches the stall wording
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Change nextWall stall text to name 2 logs for the next tile and 5 kept for a house separately.
2. Update sim duty test to TestDutyStallNamesTilePrice with 6 logs.
3. Update textplay test fixture and docs/history.md wording.
4. Run go vet ./... and go test ./...
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Ran go vet ./... and go test ./...; generated window proof at /tmp/step78.png showing the selected duty stall text.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Changed the duty stall text from "needs 7 logs in stock: 5 kept for a house" to "needs 7 logs in stock: 2 for the next tile and 5 kept for a house". Updated sim/duty_test.go to TestDutyStallNamesTilePrice with 6 logs, textplay/main_test.go fixture, and docs/history.md wording. Verified with go vet ./..., go test ./..., and a window picture.
<!-- SECTION:FINAL_SUMMARY:END -->
