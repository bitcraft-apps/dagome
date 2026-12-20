---
id: STEP-57
title: Make one farmer feed about two households
status: Done
assignee: []
created_date: '2026-12-20T21:29:49Z'
updated_date: '2026-12-20T22:13:52Z'
labels: []
dependencies:
  - STEP-52
  - STEP-56
ordinal: 52000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Playtest finding: grain was cheap and everything too easy; one fixed recipe won because one farmer feeds about three households, so grain piled up. Balance runs with HarvestGrain at 2 or 3 under the readable pace showed the economy still needs room for woodcutters and stronghold duty, so aim for about two households fed per farmer, not one. After STEP-52, change one number at a time from its new baseline, compare `go run ./balance` before and after each, update the old one-farmer-feeds-three test and the scripted balance players to build enough farmers and houses, and keep every scripted player finishing the ring with no dead ends. Then replace the provisional goal household count and hold time with final values taken from those balance runs and report the before/after table.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestFarmerFeedRatio: one farmer feeding its own household and one other household keeps both fed for 60,000 ticks, while a third household goes hungry before 60,000 ticks
- [x] #2 `go run ./balance`: all four scripted players finish the ring on seed 1 and no scripted player hits a dead end on seeds 1 to 20
- [x] #3 TestPlayers: every scripted player builds a household on stronghold duty and finishes the ring after the player start tick
- [x] #4 The goal household count and hold time equal the values chosen from the balance runs, and the PR reports the before/after balance table for each yield tried
- [x] #5 `docs/history.md` Field section states the new grain per harvest
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Validation: a farmer's renewed fields sit about 5 tiles out, so in balance games he delivers every ~3600 ticks: about 2.2 households per farmer at HarvestGrain 4, 1.7 at 3, 1.1 at 2. In the test setup the 10 starting grain carried a third household to tick 40000 (yield 4), so the user chose yield 4 and AC #1's window of 60000 ticks. Tried yields 5, 4, 3, 2 with go run ./balance; at 3 even three farmers for six households won only 25% for the late player. Goal set from the runs to 4 households for 3 minutes: sensible 90%, late 80%, woodcutters 90% win at a median of 13m34s to 15m26s. The balance report gained goal won and median win time columns.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
HarvestGrain 5 -> 4, so one farmer feeds about two households. TestFarmerFeedRatio replaces TestOneFarmerFeedsThree. Scripted players build a second farmer (fast: one in about three houses). The balance report shows goal wins and median win time. Goal: 4 households fed for 10800 ticks (3 min). Docs updated (history Field, Grain, Scenario goal; design players and report). Verified: go vet ./..., go test -count=1 ./..., go run ./balance: no dead ends, all players finish the ring on seed 1; fast still finishes only 45% of seeds, as before (50%).
<!-- SECTION:FINAL_SUMMARY:END -->
