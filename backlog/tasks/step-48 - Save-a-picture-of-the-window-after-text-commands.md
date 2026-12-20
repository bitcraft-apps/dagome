---
id: STEP-48
title: Save a picture of the window after text commands
status: Done
assignee: []
created_date: '2026-12-20T16:44:46Z'
updated_date: '2026-12-20T18:16:13Z'
labels: []
dependencies:
  - STEP-37
  - STEP-46
ordinal: 46000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Proof images for pull requests need a temporary build each time, because mouse clicks cannot be scripted. At least five pull requests (23, 34, 36, 56 and 58) built one and threw it away. One command now plays the textplay commands and saves what the window draws.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Check: one documented command with house 34 35, wait 1500, house 35 35, job 35 35 twice and wait 3000 writes a PNG that shows the full palisade ring and 11 logs
- [x] #2 The picture comes from the same Draw code as the game
- [x] #3 AGENTS.md names the command
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Move the command runner out of textplay into a package that the window can import; textplay prints the same text
2. Add a -picture flag to the game that plays commands from the standard input, draws one frame with Draw and saves it
3. Name the command in AGENTS.md
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Since STEP-47 the first commands, house 34 35 and wait 8000, give no palisade and 52 logs, so criterion 1 got new commands and a new number. The game window opens for a moment, because Ebitengine draws only while a game runs.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
go run . -picture FILE plays textplay commands from the standard input and saves one frame of the real Draw code. A refused placement shows its reason in the picture; an unknown command stops with an error. The command runner moved from textplay to package command, and textplay prints the same text. TestPlay covers the commands; go vet and go test pass.
<!-- SECTION:FINAL_SUMMARY:END -->
