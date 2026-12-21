---
id: STEP-62
title: Name the log reserve when stronghold duty waits for logs
status: To Do
assignee: []
created_date: '2026-12-21T06:41:56Z'
labels: []
dependencies: []
ordinal: 57000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In the agent playtest the palisade stood at 8/12 for about 4000 ticks on both seeds while the stock showed 5 or 6 logs and every duty house said only "no logs". Duty starts a palisade segment only when the stronghold holds PalisadeCost+HouseCost logs, because it keeps HouseCost logs for a house, and nothing on screen says so. The player guessed the reserve. The duty stall now names the logs it waits for and the logs kept for a house, so the player can choose to build a house or add a woodcutter.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestDutyReserveStall: with 6 logs in the stronghold a duty house stall names the 7 logs it needs and the 5 kept for a house, built from PalisadeCost and HouseCost
- [ ] #2 The window and textplay show the same stall text
- [ ] #3 docs/history.md stall wording is updated
<!-- AC:END -->
