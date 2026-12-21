---
id: STEP-68
title: Explain the seed flag in the textplay help
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-21T06:42:11Z'
updated_date: '2026-12-21T08:48:46Z'
labels: []
dependencies: []
ordinal: 63000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The agent playtest could not tell what "the game window uses 1" in the -seed help means. The window has no seed flag and always plays map 1. The flag help now says that.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestSeedFlagUsage: the -seed usage says the window always plays map 1
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add TestSeedFlagUsage on the registered -seed flag and see it fail
2. Say in the usage that the window has no such flag and always plays map 1
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The -seed help of textplay now says: the seed of the map; the game window has no such flag and always plays map 1. Only the text changes; the flag is now a package variable, so TestSeedFlagUsage reads the usage of the real flag. The test fails on the old text. go vet ./... and go test ./... pass, and go run ./textplay -h shows the new line.
<!-- SECTION:FINAL_SUMMARY:END -->
