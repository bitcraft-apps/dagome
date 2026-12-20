---
id: STEP-59
title: Make stall and help messages name their cause
status: To Do
assignee: []
created_date: '2026-12-20T21:29:58Z'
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
- [ ] #1 TestNoTreesMessage: a woodcutter with no reachable wood shows "no trees within 6 tiles" using sim.WorkRange
- [ ] #2 TestJobHelp: the job help gives the cycle order no job, woodcutter, farmer, stronghold duty, no job
- [ ] #3 The screen states that one household eats one grain per sim.EatTicks ticks
<!-- AC:END -->
