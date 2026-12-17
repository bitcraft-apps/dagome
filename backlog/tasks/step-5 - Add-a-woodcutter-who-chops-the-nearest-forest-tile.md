---
id: STEP-5
title: Add a woodcutter who chops the nearest forest tile
status: Done
assignee: []
created_date: '2026-12-17T16:07:35Z'
updated_date: '2026-12-17T16:07:41Z'
labels: []
dependencies:
  - STEP-4
references:
  - https://github.com/bitcraft-apps/dagome/pull/5
  - >-
    https://github.com/bitcraft-apps/dagome/commit/b55745d018ff8795f8ec73bc961ae213ca492c88
ordinal: 5000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Each hut gets a woodcutter who walks by A* to the nearest forest tile with wood, takes 1 wood every 60 ticks and moves on when the tile turns to grass. Draft PR #5 was closed unmerged; its change landed on main as commit b55745d.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestWoodcutter: the woodcutter picks the nearer forest tile and it has TreeWood-2 wood after two chops
- [x] #2 TestWoodcutter: an emptied tile turns to grass before he walks to the next tile
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Each hut's woodcutter chops the nearest forest tile until it turns to grass.
<!-- SECTION:FINAL_SUMMARY:END -->
