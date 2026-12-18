---
id: STEP-31
title: Let one farmer work a field at a time
status: To Do
assignee: []
created_date: '2026-12-18T09:30:58Z'
labels: []
dependencies:
  - STEP-17
ordinal: 32000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Every farmer works the field nearest to his house, so neighbouring farmers crowd onto one field while other fields lie idle. Each of them brings in a full harvest, so the field wears out sooner, and work on a harvest that another farmer takes first is lost: four farmers wore a field out in 616 ticks, one in 1936, for the same 15 grain. A field now has one farmer at a time and the others go to the next nearest free field; a farmer with no free field stalls with "no field". This sets how much grain comes in, so it should land before STEP-18. The one-farmer rule is invented, marked in docs/history.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestFarmersSpreadOverFields: two farmer households with two fields work different fields, and with one field the second house reports "no field"
- [ ] #2 A field is free for another farmer once its farmer's household switches to woodcutting
- [ ] #3 go run . shows two farmer households working two different fields
<!-- AC:END -->
