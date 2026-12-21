---
id: STEP-74
title: Keep a placement refusal in the panel until the next map click
status: To Do
assignee: []
created_date: '2026-12-21T09:14:03Z'
labels: []
dependencies:
  - STEP-69
documentation:
  - docs/design.md
ordinal: 69000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A refused placement shows its reason for only 2 seconds. The reason now stands in the side panel, away from the map tile the player looks at, so it can be gone before the player reads it and the refusal looks like a click that did nothing. STEP-72 also shows refusals in the panel, while a building is picked, and does not say how long they stay.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestPlaceMessage: a refusal still shows after 10 seconds of frames, where today it is hidden after 2 seconds
- [ ] #2 The next click on the map replaces or clears the refusal, also when that click selects a house or changes its job
- [ ] #3 A click in the panel that does nothing keeps the refusal
- [ ] #4 A refused command in a -picture run still shows its reason until a later command succeeds
<!-- AC:END -->
