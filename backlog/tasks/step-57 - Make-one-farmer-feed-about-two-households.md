---
id: STEP-57
title: Make one farmer feed about two households
status: To Do
assignee: []
created_date: '2026-12-20T21:29:49Z'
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
- [ ] #1 TestFarmerFeedRatio: one farmer feeding its own household and one other household keeps both fed for 20,000 ticks, while a third household goes hungry before 20,000 ticks
- [ ] #2 `go run ./balance`: all four scripted players finish the ring on seed 1 and no scripted player hits a dead end on seeds 1 to 20
- [ ] #3 TestPlayers: every scripted player builds a household on stronghold duty and finishes the ring after the player start tick
- [ ] #4 The goal household count and hold time equal the values chosen from the balance runs, and the PR reports the before/after balance table for each yield tried
- [ ] #5 `docs/history.md` Field section states the new grain per harvest
<!-- AC:END -->
