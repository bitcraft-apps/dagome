---
id: STEP-76
title: Say that a hungry farmer keeps working and changing jobs is free
status: To Do
assignee: []
created_date: '2026-12-21T12:51:33Z'
labels: []
dependencies: []
ordinal: 71000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
With grain at 0 the screen says households are idle with no grain and a selected duty house says no grain, which reads as a dead end. The rules let the player recover: a hungry farmer household keeps working, and changing an existing house job costs no logs. When grain is 0, the status and the selected-house panel should name that path back, and the farmer rule should say it keeps working while hungry. This shows in the window panel and in textplay.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestGrainZeroRecoveryRule: with grain at 0 the status names that a farmer household keeps working and switching a house to farmer is free
- [ ] #2 The farmer rule says a hungry farmer household keeps working
- [ ] #3 docs/history.md matches the shown recovery wording
<!-- AC:END -->
