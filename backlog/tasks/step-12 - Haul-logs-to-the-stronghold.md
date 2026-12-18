---
id: STEP-12
title: Haul logs to the stronghold
status: Done
assignee: []
created_date: '2026-12-17T19:02:35Z'
updated_date: '2026-12-18T07:00:28Z'
labels: []
dependencies:
  - STEP-11
ordinal: 13000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Logs stay at each house and no single store holds them, so the economy has no centre. The stronghold is the seat and keeps the stock: woodcutters carry each log home to the stronghold instead of their house, the stronghold starts with 10 logs, and the stock shows on screen. The starting stock and one central pool are game simplifications, marked in docs/history.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestHaulLogs: one round trip leaves 11 logs in the stronghold and no logs at the house
- [x] #2 go run . shows the stronghold log stock on screen
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add a Logs stock to Stronghold, starting at 10 in NewWorld, and drop House.Logs.
2. Make the woodcutter carry each log to the stronghold and add TestHaulLogs plus updated tests.
3. Draw the stronghold log stock in main.go.
4. Update docs/history.md (Stronghold, House, Woods, Logs) with the starting stock and central pool as simplifications.
5. Run go vet ./..., go test ./..., verify the game visually, and close STEP-12 in the same commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Verified: TestHaulLogs passes (one round trip takes the stronghold from 10 to 11 logs with none stored at the house); TestWoodcutter, TestWoodcutterRange and TestSpeed pass; go vet ./... and go test ./... pass. Built and ran the game; the stronghold shows its log stock on screen (screenshot captured). docs/history.md marks the starting 10 logs and the one central pool as simplifications in Stronghold, House, Woods and Logs.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Woodcutters now carry each log to the stronghold instead of their house. Stronghold keeps the one log stock, starts at 10 logs (StartingLogs), and shows the count on screen; House no longer stores logs. Added TestHaulLogs and updated the woodcutter tests. Updated docs/history.md for Stronghold, House, Woods and Logs with the starting stock and central pool marked as invented or simplified. go vet ./... and go test ./... pass; the game runs and shows 10 above the stronghold.
<!-- SECTION:FINAL_SUMMARY:END -->
