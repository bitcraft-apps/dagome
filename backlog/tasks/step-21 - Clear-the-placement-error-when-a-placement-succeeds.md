---
id: STEP-21
title: Clear the placement error when a placement succeeds
status: To Do
assignee: []
created_date: '2026-12-18T07:53:09Z'
labels: []
dependencies: []
ordinal: 22000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A placement error stays on screen for its full two seconds even after a successful placement, so a player who retries in that window still sees the old refusal; for example, after a "not enough logs" refusal, placing a house on a valid tile leaves the refusal message visible. A successful placement now clears the message at once. This is UI feedback, not a game element, so docs/history.md needs no entry.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestPlaceMessage: a refused placement sets an error message and a later successful placement clears it
- [ ] #2 go run . clears the refusal message after a valid house placement
<!-- AC:END -->
