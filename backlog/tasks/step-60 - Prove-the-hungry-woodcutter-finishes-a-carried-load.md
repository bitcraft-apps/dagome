---
id: STEP-60
title: Prove the hungry woodcutter finishes a carried load
status: Done
assignee: []
created_date: '2026-12-20T21:46:35Z'
updated_date: '2026-12-20T21:46:38Z'
labels: []
dependencies:
  - STEP-18
ordinal: 55000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A review of PR #51 noted that TestEating lets a hungry woodcutter finish a load already on the way, but never checks that he carries one when hunger starts. If he carried nothing, the wait would end at once and the finish-the-load rule would go untested without any failure. No game behaviour changes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestEating fails if the woodcutter carries no load on the tick his household turns hungry, so the carried-load finish path is always exercised
<!-- AC:END -->
