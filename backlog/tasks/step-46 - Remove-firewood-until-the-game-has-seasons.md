---
id: STEP-46
title: Remove firewood until the game has seasons
status: To Do
assignee: []
created_date: '2026-12-20T16:24:02Z'
labels: []
dependencies:
  - STEP-16
ordinal: 26100
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The hearth burns 1 log every 120 ticks from the first tick, but nothing happens when it goes out and no season explains the need. The player has to watch the log stock for no reason he can see. The owner rejected this after watching the game. Stocking up before winter is the interesting decision, and it needs seasons, which are on the Later list in docs/design.md. Firewood comes back with them, when homes need heat and cold has a consequence. The hearth did burn in summer for cooking and bread, so this is a simplification and not a historical claim. Until STEP-47 the palisade still builds itself, so only the firewood drain goes away here.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestNoFirewood: with a complete palisade ring and no households the log stock is the same after 1200 ticks
- [ ] #2 docs/design.md no longer has the hearth in the MVP goal, and lists firewood next to seasons under Later
- [ ] #3 docs/history.md no longer describes firewood as built and says that leaving it out is a simplification
<!-- AC:END -->
