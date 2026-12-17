---
id: STEP-1
title: Add start map and window with a 16x16 terrain grid
status: Done
assignee: []
created_date: '2026-12-17T16:07:34Z'
updated_date: '2026-12-17T16:07:40Z'
labels: []
dependencies: []
references:
  - >-
    https://github.com/bitcraft-apps/dagome/commit/0b46f9caac649b0c57ece676e0e3f9a3c0a74acf
ordinal: 1000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Package sim parses the start map into grass, forest and water tiles; main.go draws each tile as a 32 px square in a 512x512 window. Landed as commit 0b46f9c without a PR.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestParse: StartMap parses to 16x16 and contains grass, forest and water
- [x] #2 TestParse: Parse rejects a map with a short line
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Start map parses into a 16x16 terrain grid drawn as 32 px squares.
<!-- SECTION:FINAL_SUMMARY:END -->
