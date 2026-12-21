---
id: STEP-85
title: Show the wood left in a woodcutter's range
status: Done
assignee: []
created_date: '2026-12-21T13:15:39Z'
updated_date: '2026-12-21T13:28:30Z'
labels: []
dependencies: []
ordinal: 80000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In the 2026-12-21 playtest, seed 2 woodcutters exhausted their 6-tile forest without warning and the player read it as a dead end. Seed 2 is not a reachable dead end: it has 4005 wood, 0 within Chebyshev 6 of the stronghold but 40 within Manhattan 6 of tile 31,34; after local exhaustion the player still has 11 logs and 3959 wood remains, and the existing placement guard plus free job changes let a household recover by building near remaining forest. The gap is visibility: the screen never shows how much wood lies within the woodcutter's 6-tile range, so exhaustion is a surprise. A selected woodcutter now shows the wood left in range as a small whole number, dropping as it is chopped, so the shortage is visible before the stall. No destroy or move house, forest regrowth, new range rule or palisade-clearing change is added. Decision: where to place a woodcutter and when to switch his job or build nearer other wood before he runs out.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestWoodcutterShowsWoodLeftInRange: selecting a woodcutter shows the wood left within 6 tiles (40 on seed 2 at house 31,34) and the number drops after a chop
- [x] #2 TestSeed2WoodDepletionRecovery: after local reachable wood on seed 2 is exhausted, changing the household job and building a house near remaining forest gets logs again while DeadEnd stays false
- [x] #3 docs/history.md Woods states the selected woodcutter shows the wood left within the 6-tile range
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Expose the selected woodcutter's reachable wood left (woodInRange) in World.Status only for Woodcutter houses, so the window panel and textplay both show it.
2. Add TestWoodcutterShowsWoodLeftInRange and TestSeed2WoodDepletionRecovery in sim.
3. Update textplay select help and docs/history.md Woods.
4. Run go vet ./... and go test ./..., capture window proof, then close the task in the commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
World.Status now adds "N wood left within 6 tiles" under the selected house line for a woodcutter, so both the window panel and textplay show it.
Added TestWoodcutterShowsWoodLeftInRange (40 on seed 2 at 31,34, then 39 after the first chop) and TestSeed2WoodDepletionRecovery (local exhaustion, job change, new house near remaining forest, logs return, DeadEnd stays false).
Updated docs/history.md Woods and the textplay select help. go vet ./... and go test ./... pass.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A selected woodcutter now shows the wood left within 6 tiles, updating as wood is chopped, in the window panel and textplay via World.Status.
Tests: TestWoodcutterShowsWoodLeftInRange and TestSeed2WoodDepletionRecovery. go vet ./... and go test ./... pass.
Docs: docs/history.md Woods updated and textplay select help mentions the wood left.
<!-- SECTION:FINAL_SUMMARY:END -->
