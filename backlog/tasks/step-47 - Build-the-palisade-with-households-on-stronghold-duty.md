---
id: STEP-47
title: Build the palisade with households on stronghold duty
status: Done
assignee: []
created_date: '2026-12-20T16:24:04Z'
updated_date: '2026-12-20T17:41:00Z'
labels: []
dependencies:
  - STEP-46
  - STEP-15
  - STEP-18
references:
  - https://bibliotekanauki.pl/books/1790346.pdf
ordinal: 26200
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The palisade builds itself and takes 4 of the 10 starting logs in the first 120 ticks, so the game decides what is built and the player loses a house without doing anything. The owner rejected this after watching the game: the player decides what is built and who works on it, and workers do the routine. This replaces a rejected rule, so the owner let it go ahead before the playtest of milestone 1.

Stronghold duty becomes the third job of a household. The player decides between the wall now and a stronger economy first: the ring costs 24 logs, and a household on duty brings in no wood or grain. Duty always leaves 5 logs, the price of a house. Without that, a player whose only house stands on open land could spend the last logs on the wall and never get another one. A shortage shows as "no logs" at the house, and the player fixes it with a woodcutter.

Call it a duty, not a builder profession. That people had to build and repair strongholds for the ruler is known from later sources (K. Modzelewski, Chłopi w monarchii wczesnopiastowskiej, with a complaint from 1236) and is only inferred for the 10th century. The passage was read through a search summary, so check it in the book before citing it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestStrongholdDuty: a household on duty carries logs from the stronghold and raises the whole ring for 2 logs per tile, and no tile rises while no household is on duty
- [x] #2 TestUntouchedWorld: with no player action a new game still has its starting logs and grain and no palisade after 10000 ticks
- [x] #3 TestDutyKeepsHousePrice: duty never takes the stock below 5 logs, the house shows "no logs" meanwhile, and work goes on when logs arrive
- [x] #4 TestDutyRecovery: with the only house on open land and the stock down to what duty leaves, the player can still build a house near trees and get logs again
- [x] #5 Changing the job or finishing the ring loses no logs that a worker carries, and a household with a finished ring shows why it does no work
- [x] #6 A hungry household on duty stops with "no grain", as a woodcutter household does
- [x] #7 A click on a house goes from woodcutter to farmer to stronghold duty and back, and the window and textplay show which job it has
- [x] #8 docs/history.md describes stronghold duty as inferred and names one household doing the work of many as a simplification
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Replace the automatic palisade with a third household job in sim
2. Carry the 2 logs of a tile from the stronghold to a ring tile, and back when the job changes
3. Show the job and the load in the window and textplay
4. Update docs/history.md
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
A worker on duty carries both logs of a tile in one trip. A hungry one still walks to the tile with his load but raises nothing until he eats. Logs go back to the stronghold when the job changes. The 1236 complaint and the duty were checked in Modzelewski's book, pp. 69-70 of the online edition.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The palisade no longer builds itself. A third household job, stronghold duty, carries 2 logs per tile from the stronghold and raises the ring, and always leaves 5 logs. The window and textplay show the job, the load and the reason for a stall. go vet and go test pass.
<!-- SECTION:FINAL_SUMMARY:END -->
