---
id: STEP-38
title: Tighten the stronghold placement checks
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-18T10:34:37Z'
updated_date: '2026-12-20T18:51:24Z'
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
- [x] #1 TestWoodcutter: the generated-world case picks a seed that put forest under the stronghold before STEP-33 and the woodcutter still delivers logs
- [x] #2 TestStronghold: the grass check reports an out-of-bounds stronghold tile instead of panicking
- [x] #3 NewWorld's panic says the map has no 2×2 grass for the stronghold
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Use generated seed 7 in TestWoodcutter's generated-world case and check the stronghold stands on grass while the woodcutter delivers logs.
2. Make checkOnGrass report out-of-bounds stronghold tiles without panicking, with a test that observes the report.
3. Update NewWorld's panic to name the missing 2x2 grass and run go vet ./... and go test ./....
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
TestWoodcutter's generated world now uses seed 7 (forest under the stronghold before STEP-33) and calls checkOnGrass while still delivering logs. checkOnGrass reports out-of-bounds tiles without panicking, verified with TestStrongholdGrassCheckReportsOutside. NewWorld's panic now names the missing 2×2 grass, verified with TestNewWorldPanicNamesMissingGrass.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The generated-world woodcutter test uses seed 7 and checks the stronghold is on grass, checkOnGrass reports outside tiles without panicking, and NewWorld's panic names the missing 2×2 grass. go vet ./... and go test ./... pass.
<!-- SECTION:FINAL_SUMMARY:END -->
