---
id: STEP-86
title: Replace the goal text with a goal block in the panel
status: Done
assignee:
  - '@pi'
created_date: '2026-12-21T13:47:58Z'
updated_date: '2026-12-21T14:00:10Z'
labels: []
dependencies: []
documentation:
  - docs/design.md
ordinal: 81000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The side panel still prints the goal as debug prose: a fed-count line, a hold line, a standing rules sentence, a palisade line and a raw tick, with the win and reset notices mixed into the same text feed. The player has to read a paragraph to learn whether the goal is within reach and what is missing. The first step of the HUD redesign replaces only the goal part of the always-visible panel with an at-a-glance block: a "Found the stronghold" header (English text keeps "stronghold", not the Polish name), household pips with an X/Y count, a palisade done/missing marker, a hold bar, and one short hint line whose priority is won, hold reset, no grain, incomplete palisade, hold running, too few fed. The hint explains a reset for the existing notice window. The rest of the panel text stays as it is for later steps, but the standing goal rules sentence, the always-visible palisade 12/12 line and the tick line leave the screen. The block is drawn with warm colours and simple code-drawn icons, no texture or skin yet.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestGoalState: the structured goal state reports fed households, GoalHouseholds, palisade complete, hold progress against GoalHoldTicks, the reset notice, won and the single hint with priority won, reset, no grain, palisade incomplete, hold running, then fed count
- [x] #2 The panel shows the "Found the stronghold" block with household pips and X/Y, a palisade done/missing marker, a hold bar with no tick or second numbers and one hint line; the standing rules sentence, always-visible palisade 12/12 line and tick line are gone
- [x] #3 A -picture image shows the goal block in the panel at rest and at full hold
- [x] #4 textplay prints the same goal facts and hint as the panel in the same order and drops the old goal prose lines
- [x] #5 A reset within the notice window shows the reset hint and empties the hold bar; after the window the hint returns to the normal priority
- [x] #6 FPS and TPS still show while stress walkers exist, and the other panel text (speed, logs, grain, selected-object text, build rule, refusal, field notice) is unchanged
- [x] #7 docs/design.md names the scenario "Found the stronghold" in English and its HUD section describes the structured goal readout
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add GoalState and World.Goal with fed/need, palisade complete, hold/hold ticks, reset, won and one hint in priority order; test TestGoalState and update goal tests.
2. Drop the goal prose, tick, palisade status, standing rule and win line from Status; keep other panel text and textplay parity for goal facts/hint; update sim and textplay tests.
3. Draw the Found the stronghold block at the top of the panel with code-drawn pips, palisade marker, hold bar and hint, using warm colours; reserve top space in the panel layout; update panel tests and docs/design.md.
4. Run go vet and go test, capture -picture proofs at rest and full hold, then finalize.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
TestGoalState covers the structured state and hint priority including reset window expiry; TestGoalHintsFitPanel and TestGoalBlockSpace cover panel fit; textplay TestScreen and TestWinStatus cover parity; -picture at rest and at full hold show the block; go vet and go test ./... pass.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Replaced the goal prose in the side panel with the Found the stronghold block: household pips with X/Y, a palisade done/missing marker, a hold bar without numbers and one hint line with priority won, reset, no grain, palisade, hold, fed. sim exposes GoalState and World.Goal; Status drops the goal rules sentence, palisade line, tick and win lines. textplay prints the same goal facts and hint. docs/design.md names the scenario Found the stronghold and describes the readout. go vet ./... and go test ./... pass; -picture images at rest and full hold show the block.
<!-- SECTION:FINAL_SUMMARY:END -->
