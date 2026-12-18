---
id: STEP-22
title: Assert the house refusal message in TestHouseCost
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-18T07:53:10Z'
updated_date: '2026-12-18T09:17:32Z'
labels: []
dependencies:
  - STEP-13
ordinal: 23000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
TestHouseCost only checks that a placement with fewer than 5 logs fails, so a vague or empty error would pass even though the screen is meant to say why. The test now checks that the refusal error names the 5-log house cost. No game behavior changes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestHouseCost: a refusal with fewer than 5 logs returns an error that names the 5-log house cost
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Assert in TestHouseCost that the refusal error names the HouseCost price.
2. Run go vet ./... and go test ./..., and check that the test fails on a vague error.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
go vet ./... and go test -count=1 ./... pass. With the refusal message temporarily replaced by 'cannot build', TestHouseCost failed as intended; the message was then restored.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
TestHouseCost now checks that a refusal with fewer than 5 logs returns an error containing 'house costs 5 logs', built from HouseCost. Test-only change; no game behavior changes.
<!-- SECTION:FINAL_SUMMARY:END -->
