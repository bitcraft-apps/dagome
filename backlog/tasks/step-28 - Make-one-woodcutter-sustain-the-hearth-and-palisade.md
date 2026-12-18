---
id: STEP-28
title: Make one woodcutter sustain the hearth and palisade
status: To Do
assignee: []
created_date: '2026-12-18T08:50:50Z'
labels: []
dependencies:
  - STEP-16
ordinal: 29000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
With STEP-16 firewood the stronghold burns one log every 60 ticks while one woodcutter hauls about one log every 92 ticks, and the palisade spends 2 logs per tile from the same stock. With one house the starting stock drains to 0, the palisade stalls mid-ring and the stock oscillates between 0 and 1; the ring finishes only with a second house. A player who places one woodcutter should be able to finish the palisade ring while the hearth keeps burning. Any changed invented rate is marked in docs/history.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestOneWoodcutterPalisade: a stronghold with one woodcutter finishes its palisade ring while the hearth burns
- [ ] #2 go run . shows one placed house finishing the palisade ring while the log stock stays readable
<!-- AC:END -->
