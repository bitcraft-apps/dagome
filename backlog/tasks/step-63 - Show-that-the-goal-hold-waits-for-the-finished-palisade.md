---
id: STEP-63
title: Show that the goal hold waits for the finished palisade
status: To Do
assignee: []
created_date: '2026-12-21T06:41:59Z'
labels: []
dependencies: []
ordinal: 58000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In the agent playtest the goal line read "households fed 4 (need 4), hold 0/10800" for about 29000 ticks, from tick 11100 to the ring's completion at 40500. The player had to guess that the hold counts only once the ring is complete; it learned this from the win text. The goal line now says so while the ring is incomplete.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestGoalLineWaitsForRing: with the ring incomplete and GoalHouseholds households fed, the goal line says the hold waits for the palisade; with the ring complete it does not
- [ ] #2 The window and textplay show the same goal line
<!-- AC:END -->
