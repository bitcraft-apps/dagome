---
id: STEP-59
title: Make stall and help messages name their cause
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-20T21:29:58Z'
updated_date: '2026-12-20T21:54:13Z'
labels: []
dependencies: []
ordinal: 54000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Playtest findings: no trees did not say that the woodcutter searches only within WorkRange tiles, the job help listed job names as if job X Y woodcutter worked while only bare job X Y cycles, and the screen did not say how fast grain drains. The woodcutter stall message now names the search range, the job help states the cycle order, and the screen states one grain eaten per household per EatTicks ticks. The window and textplay show the same text.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestNoTreesMessage: a woodcutter with no reachable wood shows "no trees within 6 tiles" using sim.WorkRange
- [x] #2 TestJobHelp: the job help gives the cycle order no job, woodcutter, farmer, stronghold duty, no job
- [x] #3 The screen states that one household eats one grain per sim.EatTicks ticks
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add TestNoTreesMessage (sim), TestJobHelp (textplay) and screen grain-rate assertions; verify they fail before the code change.
2. Change the woodcutter stall message in sim/house.go to name WorkRange, update the window controls and textplay job help to state the job cycle order ending in no job, and add the grain eating rate to sim.World.Status so both the window and textplay show it.
3. Update docs/history.md stall-message wording, close STEP-59, run go vet ./..., go test ./..., go run ./balance, and capture a proof picture.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Verified: go vet ./..., go test ./..., go run ./balance (report unchanged, no dead ends). Proof picture captured from the window with house 20 60 and job 20 60: stall reads "no trees within 6 tiles", job HUD line ends in "no job", and Status shows "each household eats 1 grain every 2000 ticks". The window HUD job line was wrapped onto its own line so the trailing "no job" is not clipped.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Woodcutter stall text now names WorkRange ("no trees within 6 tiles"), the window controls and textplay job help state the full job cycle ending in no job, and World.Status shows the grain eating rate shared by both the window and textplay. Tests cover the stall message, job help cycle order and screen rate; docs/history.md reflects the new wording. go vet, go test and balance runs pass.
<!-- SECTION:FINAL_SUMMARY:END -->
