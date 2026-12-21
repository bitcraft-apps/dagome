---
id: STEP-82
title: Update the agent playtest brief for speed and current goal text
status: To Do
assignee: []
created_date: '2026-12-21T12:51:52Z'
labels: []
dependencies: []
ordinal: 77000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The dagome-playtest player brief says the game does not show the target number of households fed, but the screen shows goal: households fed X (need 4), so the brief is false and misled the first run. The brief also let the player copy human pacing: one seed, small 2000-tick waits, 11 minutes. The brief should state that the screen shows the goal status and palisade count, and tell the player it may batch commands, jump large waits, test at least two seeds and write its log incrementally.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Check: read .agents/skills/dagome-playtest/SKILL.md and confirm the player brief no longer says the target is hidden, says the screen shows the goal status and palisade count, and tells the player to batch commands, use large waits, try at least two seeds and log incrementally
<!-- AC:END -->
