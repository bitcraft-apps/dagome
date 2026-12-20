---
id: STEP-48
title: Save a picture of the window after text commands
status: To Do
assignee: []
created_date: '2026-12-20T16:44:46Z'
labels: []
dependencies:
  - STEP-37
  - STEP-46
ordinal: 46000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Proof images for pull requests need a temporary build each time, because mouse clicks cannot be scripted. At least five pull requests (23, 34, 36, 56 and 58) built one and threw it away. One command now plays the textplay commands and saves what the window draws. The 25 logs in the first criterion hold only until STEP-47 changes who builds the palisade, so update the commands and the number if this step lands later.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Check: one documented command with house 34 35 and wait 8000 writes a PNG that shows the full palisade ring and 25 logs
- [ ] #2 The picture comes from the same Draw code as the game
- [ ] #3 AGENTS.md names the command
<!-- AC:END -->
