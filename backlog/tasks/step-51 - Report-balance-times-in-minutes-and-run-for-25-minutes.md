---
id: STEP-51
title: Report balance times in minutes and run for 25 minutes
status: To Do
assignee: []
created_date: '2026-12-20T20:37:31Z'
labels: []
dependencies: []
ordinal: 48000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The balance report counts in raw ticks, so a median of 2421 reads as a number while it is only 40 seconds at 60 ticks per second. Before workers and households are slowed to a readable pace, the report has to show time in minutes and seconds and run long enough to cover a 13 to 15 minute ring at 1x. This is tooling only: game rules and results do not change, except that each scripted player plays 90000 ticks (25 minutes at 1x) instead of 20000.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `go run ./balance`: median ring time and the longest time without 5 logs show minutes and seconds alongside ticks, and each player plays 90000 ticks (25 minutes at 1x)
- [ ] #2 `TestBalanceReport`: the report includes the human-time columns and accepts the 90000-tick run
<!-- AC:END -->
