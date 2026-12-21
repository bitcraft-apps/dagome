---
id: STEP-78
title: Separate the palisade tile price from the house log reserve in the duty stall
status: To Do
assignee: []
created_date: '2026-12-21T12:51:39Z'
labels: []
dependencies: []
ordinal: 73000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The duty stall reads needs 7 logs in stock: 5 kept for a house while the palisade line says 2 logs each, so 7 looks like the price of one tile. The stall should name the 2 logs for the next tile and the 5 logs kept for a house separately, so the player sees why 7 is the threshold and what building a house costs. Visible in the window panel and textplay.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestDutyStallNamesTilePrice: with 6 logs in stock a duty stall names the 2 logs for the next tile and the 5 kept for a house separately
- [ ] #2 The window and textplay show the same stall text
- [ ] #3 docs/history.md matches the stall wording
<!-- AC:END -->
