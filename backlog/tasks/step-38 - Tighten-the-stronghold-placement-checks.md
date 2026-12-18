---
id: STEP-38
title: Tighten the stronghold placement checks
status: To Do
assignee: []
created_date: '2026-12-18T10:34:37Z'
labels: []
dependencies:
  - STEP-33
ordinal: 36000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
STEP-33 added tests for placing the stronghold on grass, but three loose ends remain. The generated-world woodcutter case passes even on the old code because seed 1 already had grass under the stronghold, so it does not catch a return to forest placement. The test helper for the stronghold tiles panics instead of reporting a tile outside the map. The NewWorld panic still says there is no land for the stronghold, though the condition is now a missing 2×2 grass spot. The woodcutter case picks a seed that put forest under the stronghold before STEP-33, the helper reports an out-of-bounds tile cleanly, and the panic names the missing grass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestWoodcutter: the generated-world case picks a seed that put forest under the stronghold before STEP-33 and the woodcutter still delivers logs
- [ ] #2 TestStronghold: the grass check reports an out-of-bounds stronghold tile instead of panicking
- [ ] #3 NewWorld's panic says the map has no 2×2 grass for the stronghold
<!-- AC:END -->
