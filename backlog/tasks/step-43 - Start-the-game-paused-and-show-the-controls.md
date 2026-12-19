---
id: STEP-43
title: Start the game paused and show the controls
status: To Do
assignee: []
created_date: '2026-12-19T09:05:41Z'
labels: []
dependencies:
  - STEP-8
  - STEP-37
ordinal: 43000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The game window starts running at once and shows no controls. The palisade and the hearth take the stock from 10 to 5 logs in the first 120 ticks, about 2 seconds, so a new player loses the second house while still looking at the screen. Nothing says how to place a house or a field, how to switch a job, that a house costs 5 logs, or that the game can be paused. The window now starts paused and shows the controls and the price of a house, so the player decides when the first log is used. Found in the agent playtest of milestone 1.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestStartPaused: a new game still has all its starting logs after 600 frames, and loses logs only after it is started
- [ ] #2 The window shows what left click, right click, Space and 1, 2 and 3 do, and what a house costs
- [ ] #3 The command list of textplay names the price of a house
<!-- AC:END -->
