---
id: STEP-26
title: Harden the palisade and woodcutter tests
status: To Do
assignee: []
created_date: '2026-12-18T08:29:22Z'
updated_date: '2026-12-20T16:24:20Z'
labels: []
dependencies:
  - STEP-14
  - STEP-47
ordinal: 27000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The palisade water test only checks that the water tile is not walled instead of asserting the exact land ring. The woodcutter tests prefill the palisade ring to stop it from spending logs, which nothing does by itself after STEP-47, so the prefill only hides what the tests depend on.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestPalisade: the water case asserts exactly the 11 land ring tiles
- [ ] #2 TestWoodcutter and TestHaulLogs pass without prefilling the palisade ring
<!-- AC:END -->
