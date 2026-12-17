---
id: STEP-4
title: Place a woodcutter hut with a left click
status: Done
assignee: []
created_date: '2026-12-17T16:07:35Z'
updated_date: '2026-12-17T16:07:40Z'
labels: []
dependencies:
  - STEP-3
references:
  - https://github.com/bitcraft-apps/dagome/pull/4
ordinal: 4000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A left click places a woodcutter hut on a free grass tile.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestPlaceHut: a hut is placed on free grass
- [x] #2 TestPlaceHut: placement on forest, water, gród, another hut or outside the map is refused
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Left click places a woodcutter hut on free grass only.
<!-- SECTION:FINAL_SUMMARY:END -->
