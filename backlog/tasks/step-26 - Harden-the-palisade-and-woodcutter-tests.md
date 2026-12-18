---
id: STEP-26
title: Harden the palisade and woodcutter tests
status: To Do
assignee: []
created_date: '2026-12-18T08:29:22Z'
labels: []
dependencies:
  - STEP-14
ordinal: 27000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The palisade water test only checks that the water tile is not walled instead of asserting the exact land ring, nothing checks that extra logs stay in the stronghold after the ring is complete, and the woodcutter tests prefill the palisade ring to stop it spending logs, coupling them to the wall completion state. Tighten those assertions and isolate the woodcutter log stock without relying on a prefilled palisade ring.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestPalisade: the water case asserts exactly the 11 land ring tiles and surplus logs stay in the stock after the ring is complete
- [ ] #2 TestWoodcutter and TestHaulLogs pass without prefilling the palisade ring
<!-- AC:END -->
