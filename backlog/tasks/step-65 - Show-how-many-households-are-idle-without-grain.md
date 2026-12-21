---
id: STEP-65
title: Show how many households are idle without grain
status: To Do
assignee: []
created_date: '2026-12-21T06:42:04Z'
labels: []
dependencies: []
ordinal: 60000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In the agent playtest's starvation test, logs stood still at 47 and the only sign was "no grain" on each house in the list. Hungry households that are not farmers stop work. The status lines now sum it up, so the shortage is seen at once and the player knows to add a farmer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestIdleWithoutGrainLine: with an empty granary and two hungry woodcutters the status shows 2 households idle with no grain; with none idle the line is absent
- [ ] #2 The window and textplay show the same line
<!-- AC:END -->
