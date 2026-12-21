---
id: STEP-77
title: State the hold rule and when it resets
status: To Do
assignee: []
created_date: '2026-12-21T12:51:36Z'
labels: []
dependencies: []
ordinal: 72000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The screen shows hold X/10800 ticks and that the hold waits for the full palisade, but never says the hold needs both the full ring and 4 fed households at once and resets to 0 if either condition fails. The player had to guess whether fed households must stay fed continuously. The status should state that rule while the hold is waiting or running. Visible in the window panel and textplay.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestHoldRuleShown: the status states that the hold needs the full palisade and 4 fed households at once and resets if either condition fails
- [ ] #2 docs/history.md matches the shown hold wording
<!-- AC:END -->
