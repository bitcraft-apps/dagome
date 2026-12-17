---
id: STEP-13
title: Charge logs for a house
status: To Do
assignee: []
created_date: '2026-12-17T19:02:59Z'
labels: []
dependencies:
  - STEP-12
ordinal: 14000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Placing houses is free, so logs have no use and expansion is no decision. Placing a house now costs 5 logs from the stronghold stock; with fewer than 5 logs it is refused and the screen says why. The price and the refusal rule are invented game rules, marked in docs/history.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestHouseCost: placing a house drops the stronghold stock by 5 and a placement with fewer than 5 logs is refused
- [ ] #2 go run . refuses a house when the stock is below 5 and says why
<!-- AC:END -->
