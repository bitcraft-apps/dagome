---
id: STEP-2
title: Add 400 A* walkers on a generated 64x64 map with an FPS counter
status: Done
assignee: []
created_date: '2026-12-17T16:07:35Z'
updated_date: '2026-12-17T16:07:40Z'
labels: []
dependencies:
  - STEP-1
references:
  - https://github.com/bitcraft-apps/dagome/pull/2
ordinal: 2000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Seeded 64x64 map, 300 units and 100 carriers walking to random goals on A* paths; main.go shows ActualFPS/ActualTPS.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestWalkersReachGoals: walkers stay on walkable tiles and reach their goals
- [x] #2 TestSameSeedSamePositions: same seed gives the same positions after 600 ticks
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
400 deterministic A* walkers run on a seeded 64x64 map with an FPS counter.
<!-- SECTION:FINAL_SUMMARY:END -->
