---
id: STEP-14
title: Build a palisade ring around the stronghold
status: To Do
assignee: []
created_date: '2026-12-17T19:03:00Z'
updated_date: '2026-12-17T19:03:29Z'
labels: []
dependencies:
  - STEP-12
ordinal: 15000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The stronghold has no wall. A 12-tile palisade ring around its 2x2 tiles is raised one segment at a time while the stronghold has logs, costing 2 logs per tile (24 for the full ring) and skipping water tiles. The wall appears tile by tile on screen. The automatic build, tile count and price are invented, marked in docs/history.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestPalisade: after the stronghold holds enough logs for 24 tiles the full land ring is walled and the stock is spent, tile by tile
- [ ] #2 go run . shows the palisade growing around the stronghold
<!-- AC:END -->
