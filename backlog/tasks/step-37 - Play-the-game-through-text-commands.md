---
id: STEP-37
title: Play the game through text commands
status: To Do
assignee: []
created_date: '2026-12-18T10:29:25Z'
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
- [ ] #1 TestTextPlay: a list of commands places a house, waits and prints the new log stock, and the same commands with the same seed print the same text twice
- [ ] #2 The text shows the map, the stronghold, the ring and gate, the stocks, the fields with harvests left, the houses with their job and stall message, and the workers with what they carry, and nothing that the screen does not show
- [ ] #3 A refused placement prints the same reason as the screen and the game goes on; an unknown command prints the list of commands
<!-- AC:END -->
