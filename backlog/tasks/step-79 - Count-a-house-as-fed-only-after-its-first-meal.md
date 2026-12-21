---
id: STEP-79
title: Count a house as fed only after its first meal
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-21T12:51:42Z'
updated_date: '2026-12-21T13:26:11Z'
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
- [x] #1 TestNewHouseFedOnlyAfterFirstMeal: a newly placed house is not in households fed until it eats, and not fed after a missed meal with no grain
- [x] #2 A house that eats counts as fed and toward the goal hold as before
- [x] #3 go run ./balance still completes the scenario without dead ends and the report is compared before and after
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Track an unfed flag on new houses, cleared when the household eats, and count only fed households in FedHouseholds.
2. Add TestNewHouseFedOnlyAfterFirstMeal and update goal/test helpers for the new rule.
3. Update docs/history.md Eating and Scenario goal sections.
4. Run go vet, go test and compare go run ./balance before and after.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Added an unfed flag to new houses, cleared on the first meal, and made FedHouseholds require a household to have eaten and not be hungry. Updated goal and window tests and docs/history.md. go vet ./..., go test ./... and go run ./balance pass; the balance report is byte-identical before and after with no dead ends.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A newly built house now starts unfed and counts in households fed only after its first meal; a missed first meal with no grain keeps it unfed until it eats. A house that eats counts toward the goal hold as before. Added TestNewHouseFedOnlyAfterFirstMeal, updated goal/window tests and docs/history.md, and verified go vet, go test and an unchanged go run ./balance report with no dead ends.
<!-- SECTION:FINAL_SUMMARY:END -->
