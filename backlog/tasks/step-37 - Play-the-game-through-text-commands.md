---
id: STEP-37
title: Play the game through text commands
status: Done
assignee: []
created_date: '2026-12-18T10:29:25Z'
updated_date: '2026-12-18T22:07:32Z'
labels: []
dependencies: []
ordinal: 38000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
An AI agent should play a milestone before the owner does and report what is broken or unclear (Agent playtest in docs/design.md). Playing through the game window is slow and cannot be repeated exactly. A text version of the game now takes one command at a time, such as placing a house, placing a field, switching a job or waiting a number of ticks, and prints what a person would see on the screen.

It must show no more than the screen does. If the screen does not say why something stopped, the text does not either, or the agent could not find that problem. The window of the game stays as it is.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestTextPlay: a list of commands places a house, waits and prints the new log stock, and the same commands with the same seed print the same text twice
- [x] #2 The text shows the map, the stronghold, the ring and gate, the stocks, the fields with harvests left, the houses with their job and stall message, and the workers with what they carry, and nothing that the screen does not show
- [x] #3 A refused placement prints the same reason as the screen and the game goes on; an unknown command prints the list of commands
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add the command textplay: it reads one command per line and prints what main.go draws, from exported sim state only.
2. Add TestTextPlay and tests for the screen text, refusals and unknown commands.
3. Say in docs/design.md and AGENTS.md how to run it.
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added the command textplay, the text version of the game: house, field, job and wait commands, one per line, each answered with the screen as text, the refusal of sim, or the list of commands. It reads only what main.go draws and does not link workers to houses. Verified with TestTextPlay, TestScreen, TestRun and a real session on seed 1.
<!-- SECTION:FINAL_SUMMARY:END -->
