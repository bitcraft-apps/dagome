---
id: STEP-28
title: Make one woodcutter sustain the hearth and palisade
status: To Do
assignee: []
created_date: '2026-12-18T08:50:50Z'
updated_date: '2026-12-18T09:23:32Z'
labels: []
dependencies:
  - STEP-16
  - STEP-29
ordinal: 29000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
With STEP-16 firewood the stronghold burns one log every 60 ticks while one woodcutter hauls about one log every 92 ticks, and the palisade spends 2 logs per tile from the same stock. The hearth stops at 5 logs, the price of a house (STEP-29), but a palisade tile needs 7 logs in stock. With one house the stock stays between 5 and 6, so the palisade stalls and one woodcutter never finishes the ring. A player who places one woodcutter should be able to finish the palisade ring while the hearth keeps burning. Any changed invented rate is marked in docs/history.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestOneWoodcutterPalisade: a stronghold with one woodcutter finishes its palisade ring while the hearth burns
- [ ] #2 go run . shows one placed house finishing the palisade ring while the log stock stays readable
<!-- AC:END -->
