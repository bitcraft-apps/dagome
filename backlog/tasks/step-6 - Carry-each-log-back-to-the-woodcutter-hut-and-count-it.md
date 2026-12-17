---
id: STEP-6
title: Carry each log back to the woodcutter hut and count it
status: Done
assignee: []
created_date: '2026-12-17T16:14:13Z'
updated_date: '2026-12-17T16:14:13Z'
labels: []
dependencies:
  - STEP-5
references:
  - https://github.com/bitcraft-apps/dagome/pull/6
ordinal: 6000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The woodcutter chops one wood, carries the log home by A*, puts it down (Hut.Logs++) and looks for the nearest forest tile from the hut. One log per trip; main.go shows the log count above each hut.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestWoodcutter: one round trip leaves TreeWood-1 wood on the tile and 1 log in the hut, with the woodcutter home empty-handed
- [x] #2 TestWoodcutter: TreeWood round trips give TreeWood logs, a grass tile and the far tile as the next target
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The woodcutter carries each log home and the hut counts it.
<!-- SECTION:FINAL_SUMMARY:END -->
