---
id: STEP-16
title: Burn firewood in the stronghold
status: To Do
assignee: []
created_date: '2026-12-17T19:03:11Z'
labels: []
dependencies:
  - STEP-12
ordinal: 17000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Logs only pile up, so the stock never falls on its own. The stronghold's hearth and bread oven now burn one log every 60 ticks; the stock and its drain show on screen, and at zero logs the hearth stops. Historically the hearth and oven burning wood is inferred from hearths found in strongholds; the fixed 60-tick rate, the year-round burn without seasons, and burning the same log used for building are invented simplifications, all marked in docs/history.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestFirewood: the stronghold stock drops by 1 every 60 ticks and stops at 0
- [ ] #2 go run . shows the log stock falling over time
<!-- AC:END -->
