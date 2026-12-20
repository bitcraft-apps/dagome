---
id: STEP-58
title: Show field renewal and what no field means
status: To Do
assignee: []
created_date: '2026-12-20T21:29:53Z'
labels: []
dependencies: []
ordinal: 53000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Playtest finding: after three harvests a field silently moved to another tile and the screen never explained why; farmers without a field showed only no field and the player assumed fields were a terrain upgrade. The screen now says when a field wears out and where the new field was tilled, keeps that notice visible on the following screen after a wait, and tells the player to place a field for a farmer that has none. The help or field status states that each farmer works one placed field and that worn-out fields renew automatically.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestFieldRenewalNotice: after the third harvest the screen names the worn field tile and the tile of the new field, and the notice is still shown after a wait that crosses the renewal
- [ ] #2 A farmer with no field shows "no field: place a field for this farmer"
- [ ] #3 The screen states that each farmer works one placed field and worn-out fields renew automatically
<!-- AC:END -->
