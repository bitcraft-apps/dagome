---
id: STEP-73
title: Show the goal hold on its own line
status: To Do
assignee: []
created_date: '2026-12-21T09:14:00Z'
labels: []
dependencies:
  - STEP-69
documentation:
  - docs/design.md
ordinal: 68000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In the side panel the goal line wraps in the middle of the hold, so its label stands at the end of one line and its numbers on the next. The hold is the progress the player watches to win, so it must read at a glance. A comment in the status code also still says that the line about the full palisade is separate to fit the window, but the panel now wraps text by itself.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestGoalStatus: the status has a line that starts with the hold and its ticks, and the line with the fed households does not contain the hold
- [ ] #2 In a -picture image of the panel neither the goal line nor the hold line wraps, also at the full hold
- [ ] #3 textplay shows the same lines as the panel
- [ ] #4 No comment says that a status line is separate to fit the window
<!-- AC:END -->
