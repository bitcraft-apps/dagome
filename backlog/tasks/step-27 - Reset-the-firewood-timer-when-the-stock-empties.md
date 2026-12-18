---
id: STEP-27
title: Reset the firewood timer when the stock empties
status: To Do
assignee: []
created_date: '2026-12-18T08:50:48Z'
labels: []
dependencies:
  - STEP-13
  - STEP-16
ordinal: 28000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The firewood timer can carry progress across a moment when the stronghold stock is empty, so a log delivered after another drain takes the last log would burn almost at once instead of after 60 ticks. Today only firewood and the palisade drain logs and the palisade never spends the last one, but charging logs for a house (STEP-13) adds a sink that can empty the stock. The hearth should always burn a fresh log 60 ticks after it arrives.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestFirewoodTimer: after the stock reaches 0 and a log arrives, it burns exactly 60 ticks later
<!-- AC:END -->
