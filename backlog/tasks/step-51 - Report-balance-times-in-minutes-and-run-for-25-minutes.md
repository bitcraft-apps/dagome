---
id: STEP-51
title: Report balance times in minutes and run for 25 minutes
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-20T20:37:31Z'
updated_date: '2026-12-20T20:57:57Z'
labels: []
dependencies: []
ordinal: 48000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The balance report counts in raw ticks, so a median of 2421 reads as a number while it is only 40 seconds at 60 ticks per second. Before workers and households are slowed to a readable pace, the report has to show time in minutes and seconds and run long enough to cover a 13 to 15 minute ring at 1x. This is tooling only: game rules and results do not change, except that each scripted player plays 90000 ticks (25 minutes at 1x) instead of 20000.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 `go run ./balance`: median ring time and the longest time without 5 logs show minutes and seconds alongside ticks, and each player plays 90000 ticks (25 minutes at 1x)
- [x] #2 `TestBalanceReport`: the report includes the human-time columns and accepts the 90000-tick run
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add sim.TicksPerSecond = 60 as the shared 1x timebase.
2. Make balance run 90000 ticks (25 minutes at 1x), acting once per second, and show median ring time and longest gap as ticks plus minutes and seconds.
3. Update balance tests for the human-time columns and 90000-tick run; verify go vet ./..., go test ./..., and go run ./balance.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Added sim.TicksPerSecond = 60, made balance run 25 * 60 seconds (90000 ticks), and formatted median ring time and longest log gap in ticks plus minutes and seconds. TestBalanceReport covers the 90000-tick report and keeps the barren-map dead-end check at 4000 ticks so the test stays fast. Verified: go vet ./...; go test -count=1 ./... (balance 12.7s); go run ./balance.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The balance report now uses the shared 60 ticks/second 1x timebase, runs each scripted player for 90000 ticks (25 minutes at 1x), and shows median ring time and longest log gap in minutes and seconds alongside ticks. Updated the balance test and docs/design.md. go vet ./... and go test ./... pass; go run ./balance prints the 25-minute report in about 6 seconds.
<!-- SECTION:FINAL_SUMMARY:END -->
