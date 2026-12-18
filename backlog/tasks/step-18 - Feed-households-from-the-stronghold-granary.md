---
id: STEP-18
title: Feed households from the stronghold granary
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-17T19:03:13Z'
updated_date: '2026-12-18T12:08:03Z'
labels: []
dependencies:
  - STEP-17
  - STEP-31
  - STEP-34
ordinal: 19000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Grain only piles up, so nothing makes the player weigh food against wood. Every household now eats 1 grain from the stronghold granary every 450 ticks. A woodcutter household that finds no grain stops working until it can eat again, and its house shows 'no grain'. A hungry farmer household keeps working, so the player can always get out of a shortage: fields are free, and any house can be switched to farming. The stronghold starts with 10 grain, so the first households can eat until the first harvest.

The decision for the player is how many households farm and how many cut wood. One farmer who lives up to about 10 tiles from the stronghold feeds three households, himself included. From 20 tiles away he falls short, and a fourth household goes hungry even when he lives close. The grain stock on screen shows the shortage coming and the house says why it stopped.

The first version of this step stopped farmers too, and farmers are the only source of grain, so a shortage could never end. In a simulation of 30000 ticks on the game map with two woodcutters and no grain, switching one to farming never fed the other again; with working farmers it took 664 ticks. With the old rule and no grain at the start, no household ever worked after its first meal was due.

Households keeping their own stores was the ordinary picture, so the shared granary is an inferred simplification. The 450 ticks, the 10 grain and hungry farmers working on are invented, all marked in docs/history.md. The numbers come from a prototype that also had farmers start new fields (STEP-34); at 400 ticks three households only broke even. They may change with balance runs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestEating: a household takes 1 grain every 450 ticks; with 0 grain a woodcutter household stops, its house reports 'no grain', and it works again as soon as it can eat
- [x] #2 TestHungerRecovery: with two hungry woodcutter households and 0 grain, switching one to farming with a field on the map gets the other one working again
- [x] #3 TestOneFarmerFeedsThree: on the game map, one farmer who lives next to the palisade ring keeps himself and two woodcutter households fed for 20000 ticks
- [x] #4 go run . shows the grain stock falling, a woodcutter house stalling with 'no grain' and the same house working again after a harvest
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add per-household eating: 1 grain from the stronghold granary every 450 ticks, starting grain 10 in NewWorld, and a 'no grain' stall for hungry woodcutter households while hungry farmers keep working.
2. Add sim tests TestEating, TestHungerRecovery and TestOneFarmerFeedsThree, and adapt existing long-running woodcutter/farmer fixtures so they stay fed.
3. Update docs/history.md for Stronghold, Granary, Grain and Eating; check docs/design.md.
4. Run go vet and go test, then verify the visible game behavior and attach proof.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented feed() in sim/eating.go with per-household timers in House (eat, hungry), StartingGrain=10 in NewWorld, a hungry woodcutter stop with Stall 'no grain' in work(), and hungry farmers working on. Added TestEating, TestHungerRecovery and TestOneFarmerFeedsThree; adapted older woodcutter/farmer fixtures to stay fed. Updated docs/history.md (Stronghold, House, Granary, Grain, Eating). Verified go vet ./..., go test -count=1 ./... and a headless Ebiten run of the game package: grain 6 -> 0 with both woodcutters showing 'no grain' -> switch one house to farming, place a field, grain 3 after harvest and the woodcutter works again.

Review pass 1 found a deadlock: a hungry farmer carrying grain switched back to woodcutting huddled on its load and never delivered it. A hungry woodcutter now finishes a load already on the way before stalling; added TestHungryFarmerSwitchedToWoodcutterDeliversGrain and adjusted TestEating for the carried-load finish.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Households now eat 1 grain from the stronghold granary every 450 ticks, starting with 10 grain in NewWorld. A woodcutter household with no grain stops working (after finishing a load already on the way) and its house shows 'no grain'; a hungry farmer household keeps working so a shortage can recover. Verified with TestEating, TestHungerRecovery, TestHungryFarmerSwitchedToWoodcutterDeliversGrain and TestOneFarmerFeedsThree (20000 ticks on the game map with a farmer beside the palisade ring feeding three households), go vet ./..., go test -count=1 ./..., and a visual game run showing grain falling, the no-grain stall and recovery after a harvest. docs/history.md updated for Stronghold, House, Granary, Grain and Eating.
<!-- SECTION:FINAL_SUMMARY:END -->
