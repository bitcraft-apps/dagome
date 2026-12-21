---
id: STEP-89
title: Record and replay a manual play session
status: To Do
assignee: []
created_date: '2026-12-21T14:40:10Z'
labels: []
dependencies: []
documentation:
  - docs/design.md
ordinal: 84000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
After a manual playtest there is nothing to inspect: the window writes no record of what the player did, so a bug or confusing moment cannot be reproduced or handed to an agent. Add a small plain-text input log for manual sessions: seed plus each player action with the tick it happened (map clicks with tile, panel picks and job choices, speed changes, pause/resume, Esc and right-click cancellations), written without changing the game rules. A replay mode plays that log from the same seed through the headless play path and reaches the same world state, and can be rendered with -picture for a screenshot. This is tooling, not a game rule; keep normal play fast and the log small enough to attach to a report.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestReplayInputLog: a recorded session of map clicks, panel build and job actions, selection, cancellation and speed changes replays from the same seed to the same tick, stocks, houses, fields, palisade, selection and speed
- [ ] #2 A manual window session writes a plain text play log with the seed, ticks and player actions, and a replay flag plays that log without the window to the same world state
- [ ] #3 Replaying a saved log with -picture renders the same final screen the session had
- [ ] #4 Recording does not change game rules or speed, and a refusal or selection in the session can be understood from the log without replaying
<!-- AC:END -->
