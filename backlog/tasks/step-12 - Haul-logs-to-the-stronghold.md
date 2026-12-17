---
id: STEP-12
title: Haul logs to the stronghold
status: To Do
assignee: []
created_date: '2026-12-17T19:02:35Z'
labels: []
dependencies:
  - STEP-11
ordinal: 13000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Logs stay at each house and no single store holds them, so the economy has no centre. The stronghold is the seat and keeps the stock: woodcutters carry each log home to the stronghold instead of their house, the stronghold starts with 10 logs, and the stock shows on screen. The starting stock and one central pool are game simplifications, marked in docs/history.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestHaulLogs: one round trip leaves 11 logs in the stronghold and no logs at the house
- [ ] #2 go run . shows the stronghold log stock on screen
<!-- AC:END -->
