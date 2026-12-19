---
id: STEP-45
title: Pin Backlog.md for agents and allow tooling steps
status: Done
assignee: []
created_date: '2026-12-19T14:50:24Z'
updated_date: '2026-12-19T14:50:35Z'
labels: []
dependencies: []
ordinal: 45000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
AGENTS.md and the dagome-steps skill tell agents to run npx backlog.md without a version. Backlog.md 2.0.0 came out on 2026-12-19, and the next such command ran it: it rewrote the Backlog.md block in AGENTS.md and no longer has the task-creation guide that the skill needs. Agents now run 1.57.4, the version the board workflow already pins, so every agent gets the same tool until an upgrade is a step of its own. The same two files also ask each step for a headless test and for a change that a player or a test can see, although tooling steps such as STEP-19 and STEP-20 have neither. They now say that tooling and infrastructure work is a step too, and that its first acceptance criterion names the check that proves it. This is developer tooling, not a game element, so docs/history.md needs no entry.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every npx backlog.md command in AGENTS.md, the dagome-steps skill and the workflows names version 1.57.4
- [x] #2 A task command run as AGENTS.md shows it leaves AGENTS.md unchanged, and the task-creation guide that the skill names prints
- [x] #3 AGENTS.md and the dagome-steps skill say that tooling and infrastructure work is a step, and what its first acceptance criterion is
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
AGENTS.md and the dagome-steps skill run Backlog.md 1.57.4, as the board workflow does, and both allow tooling and infrastructure steps whose first acceptance criterion names a check instead of a headless test. Verified: no unpinned npx command is left, the task-creation guide prints, and search, view and edit leave AGENTS.md unchanged.
<!-- SECTION:FINAL_SUMMARY:END -->
