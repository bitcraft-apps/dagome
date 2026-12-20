---
id: STEP-46
title: Remove firewood until the game has seasons
status: Done
assignee: []
created_date: '2026-12-20T16:24:02Z'
updated_date: '2026-12-20T16:39:16Z'
labels: []
dependencies:
  - STEP-16
ordinal: 26100
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The hearth burns 1 log every 120 ticks from the first tick while more than 5 logs are left, but nothing happens when it goes out and no season explains the need. The player has to watch the log stock for no reason he can see. The owner rejected this after watching the game. Stocking up before winter is the interesting decision, and it needs seasons, which are on the Later list in docs/design.md. Firewood comes back with them, when homes need heat and cold has a consequence. The hearth did burn in summer for cooking and bread, so this is a simplification and not a historical claim. Until STEP-47 the palisade still builds itself, so only the firewood drain goes away here.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestNoFirewood: with a complete palisade ring, no households and more logs than the price of a house, the log stock is the same after 1200 ticks
- [x] #2 docs/design.md no longer has the hearth in the MVP goal, and lists firewood next to seasons under Later
- [x] #3 docs/history.md has no Firewood section and no other section describes firewood as built; the Stronghold and House sections say that leaving out fuel for heating and cooking is a simplification
- [x] #4 TestOneWoodcutterPalisade and TestFirstHouseAffordable still run, without their firewood parts
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Delete sim/firewood.go and its call and field in World. 2. Add TestNoFirewood, move the two other tests of firewood_test.go, and drop the firewood logs from the palisade, gate, house, eating, world and textplay tests. 3. Update docs/design.md and docs/history.md.
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The stronghold no longer burns logs. On seed 1 with no player action the stock stays at 6 logs instead of falling to 5; with one woodcutter house at 34,35 the ring is complete and 25 logs are left after 8000 ticks, where it was unfinished with 5 logs before. TestNoFirewood fails on the old code and passes now. go vet and go test pass. Logs have no lasting use once the ring and the houses are built; the owner's playtest should show whether that matters.
<!-- SECTION:FINAL_SUMMARY:END -->
