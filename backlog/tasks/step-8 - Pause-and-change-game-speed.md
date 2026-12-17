---
id: STEP-8
title: Pause and change game speed
status: To Do
assignee: []
created_date: '2026-12-17T16:35:58Z'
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
- [ ] #1 TestSpeed: the same seed and the same hut placements give the same world after 600 ticks at 1x as after 150 frames at 4x
- [ ] #2 TestSpeed: while paused, 100 frames change nothing
- [ ] #3 go run .: Space pauses, and 1, 2 and 3 change the speed, shown on screen
<!-- AC:END -->
