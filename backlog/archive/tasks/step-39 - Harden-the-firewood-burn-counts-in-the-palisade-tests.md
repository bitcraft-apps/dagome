---
id: STEP-39
title: Harden the firewood burn counts in the palisade tests
status: To Do
assignee: []
created_date: '2026-12-18T11:08:31Z'
labels: []
dependencies:
  - STEP-28
ordinal: 39000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The STEP-28 woodcutter test spots a firewood burn by a one-log drop that no palisade tile accounts for, so a burn on the same tick as a log delivery is missed. The palisade and gate tests also derive expected firewood burns by dividing PalisadeTicks by FirewoodTicks, which only holds while the firewood rate is a multiple of the palisade build time. A future rate change could make these tests pass for the wrong reason or stop checking the hearth. The tests should account for every delivered and spent log so they check the firewood drain and the palisade cost independently of tick alignment.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestOneWoodcutterPalisade: every firewood burn is counted even when a log is delivered on the same tick
- [ ] #2 TestPalisade and TestGate assert firewood burns and palisade spending without assuming FirewoodTicks is a multiple of PalisadeTicks
<!-- AC:END -->
