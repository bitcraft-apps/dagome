---
id: STEP-17
title: Add fields and farmers
status: To Do
assignee: []
created_date: '2026-12-17T19:03:12Z'
labels: []
dependencies:
  - STEP-12
ordinal: 18000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The settlement has no food. A field can be placed on free grass; it yields grain for 3 harvests and then turns back to grass. Each house's household has a job the player sets, woodcutter or farmer; a farmer household works the nearest field and carries each harvest to the stronghold granary, and the grain stock shows on screen. Shifting fields that are abandoned after a few harvests are inferred from early Piast farming; the 3-harvest count and the rates are invented, marked in docs/history.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestFieldHarvest: a farmer household harvests grain into the stronghold, the field yields 3 harvests and then turns to grass, and a woodcutter household stays a woodcutter
- [ ] #2 go run . places a field, sets a house's job, and shows the grain stock
<!-- AC:END -->
