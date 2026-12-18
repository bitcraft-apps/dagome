---
id: STEP-24
title: Clear forest under palisade segments
status: To Do
assignee: []
created_date: '2026-12-18T08:29:19Z'
labels: []
dependencies:
  - STEP-14
ordinal: 25000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A forest tile on the palisade ring currently gets a wall while its trees and wood stay underneath, so woodcutters can still target trees inside the wall and the forest hides behind it. Raising a palisade segment on a forest tile now clears the tile to grass with no wood, so the ring has no standing trees inside it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestPalisade: a palisade segment raised on a forest ring tile clears it to grass with no wood
- [ ] #2 go run . shows the wall standing on cleared ground where the forest tile was
<!-- AC:END -->
