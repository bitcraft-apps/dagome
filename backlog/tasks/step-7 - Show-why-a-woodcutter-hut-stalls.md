---
id: STEP-7
title: Show why a woodcutter hut stalls
status: To Do
assignee: []
created_date: '2026-12-17T16:35:57Z'
labels: []
dependencies:
  - STEP-6
ordinal: 8000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
When a woodcutter has no work, nothing on screen says why. A woodcutter now only chops forest within a work range of 6 tiles (Manhattan) from his hut. When no forest with wood is left in range, he stands at the hut and the hut shows the label 'no trees'. The label goes away if forest in range has wood again.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestWoodcutterRange: on a hand-made map with forest only 8 tiles away, the woodcutter stays at the hut and the hut reports the stall reason 'no trees'
- [ ] #2 TestWoodcutterRange: with forest 4 tiles away, he chops it and there is no stall reason
- [ ] #3 go run .: a hut placed far from any forest shows 'no trees'
<!-- AC:END -->
