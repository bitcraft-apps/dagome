---
id: STEP-36
title: Fail a pull request when a scripted player hits a dead end
status: To Do
assignee: []
created_date: '2026-12-18T10:29:23Z'
labels: []
dependencies:
  - STEP-35
  - STEP-30
ordinal: 37000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The balance report (STEP-35) only informs, so a step that makes the game unwinnable could still be merged by someone who does not read it. A dead end is never wanted (rule 3 in docs/design.md), so it now fails the check. The other numbers stay for comparison only, because a slower or faster game is a design choice and not an error.

In a prototype the player who ignores trees got stuck on 13 of 20 maps, so this waits for STEP-30, which refuses such a first house.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestNoDeadEnds: none of the four scripted players hits a dead end on seeds 1 to 20 within 20000 ticks
- [ ] #2 A failure names the player, the seed and the tick of the last log, so the game can be replayed
<!-- AC:END -->
