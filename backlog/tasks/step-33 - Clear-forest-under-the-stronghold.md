---
id: STEP-33
title: Clear forest under the stronghold
status: To Do
assignee: []
created_date: '2026-12-18T09:35:36Z'
labels: []
dependencies: []
ordinal: 34000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The stronghold can be placed on forest, and its trees stay standing underneath. A woodcutter who chops one on the stronghold's top-left tile picks up a log with no way to walk, so he never delivers it or works again. Forest was on that tile in 67 of 300 generated maps, though not on the map the game uses now. The stronghold now stands on cleared ground, as palisade segments do since STEP-24.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestStronghold: a stronghold placed on forest leaves its four tiles as grass with no wood
- [ ] #2 TestWoodcutter: with forest where the stronghold is placed, a woodcutter keeps delivering logs
<!-- AC:END -->
