---
id: STEP-79
title: Count a house as fed only after its first meal
status: To Do
assignee: []
created_date: '2026-12-21T12:51:42Z'
labels: []
dependencies: []
ordinal: 74000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The goal line counts a newly built house as fed before it has eaten: placing four houses raised households fed from 8 to 12 at once. The scenario asks for households that have been fed for a set time, so a new house should start unfed and count once it actually eats 1 grain from the granary; if its first meal finds no grain, it stays unfed until it eats. This changes what the goal line and hold see; compare the balance report before and after.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestNewHouseFedOnlyAfterFirstMeal: a newly placed house is not in households fed until it eats, and not fed after a missed meal with no grain
- [ ] #2 A house that eats counts as fed and toward the goal hold as before
- [ ] #3 go run ./balance still completes the scenario without dead ends and the report is compared before and after
<!-- AC:END -->
