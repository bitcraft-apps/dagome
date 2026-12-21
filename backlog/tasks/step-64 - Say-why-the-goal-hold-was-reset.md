---
id: STEP-64
title: Say why the goal hold was reset
status: To Do
assignee: []
created_date: '2026-12-21T06:42:01Z'
labels: []
dependencies: []
ordinal: 59000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In the agent playtest the hold fell from 1570 to 50 between two screens, both showing 6 or more households fed. A single tick with fewer than GoalHouseholds fed households resets the hold, and nothing said so. When the hold resets after it has started, a notice names the tick and the fed count, so the player learns that grain ran short and can add a farmer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestHoldResetNotice: with the ring complete and the hold above 0, a household going hungry so that fewer than GoalHouseholds are fed shows a notice with the tick and the fed and needed counts
- [ ] #2 The notice stays on screen for as long as a field renewal notice and the window and textplay show it
<!-- AC:END -->
