---
id: STEP-27
title: Reset the firewood timer when the hearth goes out
status: To Do
assignee: []
created_date: '2026-12-18T08:50:48Z'
updated_date: '2026-12-18T11:08:30Z'
labels: []
dependencies:
  - STEP-13
  - STEP-16
  - STEP-29
ordinal: 28000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The firewood timer can carry progress across a moment when the hearth is out. The hearth burns only while the stronghold holds more than the price of a house (STEP-29), and paying for a house (STEP-13) can take the stock below that in the middle of a burn. When the stock rises above the price again, the next log burns too early: with 60 ticks of progress it burns after 60 ticks instead of 120. The hearth should always burn a full 120 ticks per log after it is lit again.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestFirewoodTimer: after a house is paid for in the middle of a burn and the stock rises above the price of a house again, the next log burns exactly 120 ticks later
<!-- AC:END -->
