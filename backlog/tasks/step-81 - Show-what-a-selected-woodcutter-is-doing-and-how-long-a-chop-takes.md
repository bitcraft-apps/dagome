---
id: STEP-81
title: Show what a selected woodcutter is doing and how long a chop takes
status: To Do
assignee: []
created_date: '2026-12-21T12:51:49Z'
labels: []
dependencies: []
ordinal: 76000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Early waits of 100 to 300 ticks looked like nothing was happening: the worker stood on a forest tile and the selected house said only woodcutter. A selected woodcutter should show his current activity, such as walking to wood, chopping, or carrying a log, and the woodcutter rule should name the 480-tick chop time. This shows in the window panel and textplay.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestSelectedWoodcutterShowsActivity: a selected woodcutter names walking, chopping or carrying as his current activity
- [ ] #2 The woodcutter rule names the 480-tick chop time
- [ ] #3 docs/history.md matches the shown activity and chop wording
<!-- AC:END -->
