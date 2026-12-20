---
id: STEP-55
title: Harden the balance report test and clarify its time wording
status: Done
assignee: []
created_date: '2026-12-20T21:03:52Z'
updated_date: '2026-12-20T21:41:24Z'
labels: []
dependencies:
  - STEP-51
ordinal: 50000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Reviewers of PR #76 noted that TestBalanceReport now runs the report on only seed 1, so the median is never checked with more than one value, and the row checks use substrings that could match the wrong cell. The docs sentence also attaches minutes and seconds only to the median even though the report shows human time for the longest log gap too. Strengthen the report test while keeping the 90000-tick run fast, and make the docs wording cover both time columns.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestBalanceReport: exact cell assertions catch a wrong two-map median and a median or longest-gap value that appears only in the wrong column
- [x] #2 TestBalanceReport still checks the 90000-tick report and keeps the barren-map dead-end check in a fast short run
- [x] #3 `docs/design.md` says both median ring time and longest log gap are shown in ticks and minutes and seconds
<!-- AC:END -->
