---
id: STEP-15
title: Block walkers at the palisade except the gate
status: To Do
assignee: []
created_date: '2026-12-17T19:03:01Z'
labels: []
dependencies:
  - STEP-14
ordinal: 16000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A complete palisade does nothing yet. It now blocks walkers, who path around it and pass through a fixed two-tile gate on the south side in line with the stronghold; a woodcutter outside the wall reaches the stronghold only through the gate. The fixed south gate is invented, marked in docs/history.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestGate: with the ring complete a walker outside reaches the stronghold only through the south gate and the wall tiles are never walked
- [ ] #2 go run . shows woodcutters going round to the gate
<!-- AC:END -->
