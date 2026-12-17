---
id: STEP-8
title: Pause and change game speed
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-17T16:35:58Z'
updated_date: '2026-12-17T18:08:29Z'
labels: []
dependencies: []
ordinal: 9000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Watching the economy needs control over time. Space pauses and resumes. Keys 1, 2 and 3 set the speed to 1x, 2x and 4x, where 4x runs 4 sim ticks per frame. The current speed or 'paused' shows on screen. The sim gives the same result at every speed, because speed only changes how many ticks run per frame.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestSpeed: the same seed and the same hut placements give the same world after 600 ticks at 1x as after 150 frames at 4x
- [x] #2 TestSpeed: while paused, 100 frames change nothing
- [x] #3 go run .: Space pauses, and 1, 2 and 3 change the speed, shown on screen
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. sim: add Speed (Paused=0, 1x, 2x, 4x) on World and Frame() that runs Speed ticks; default 1x.
2. sim/world_test.go: TestSpeed with two subtests — 600 ticks at 1x equals 150 frames at 4x on the same seed and huts; 100 frames while paused change nothing.
3. main.go: Space pauses and resumes the previous speed, keys 1, 2, 3 set 1x, 2x, 4x; Update calls w.Frame() and the speed shows on screen.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
sim.World gains Speed (Paused 0, 1x 1, 2x 2, 4x 4 — explicit values, not iota) and Frame(), which runs Speed ticks. main.go calls Frame() in Update, Space toggles paused and restores the previous speed, 1/2/3 set the speed, and the overlay shows FPS, TPS and Speed. TestSpeed covers both criteria.
<!-- SECTION:NOTES:END -->
