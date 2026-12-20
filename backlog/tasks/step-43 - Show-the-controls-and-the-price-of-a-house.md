---
id: STEP-43
title: Show the controls and the price of a house
status: Done
assignee: []
created_date: '2026-12-19T09:05:41Z'
updated_date: '2026-12-20T17:49:51Z'
labels: []
dependencies:
  - STEP-37
  - STEP-47
ordinal: 26300
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Nothing in the game window says how to place a house or a field, how to switch a job, that a house costs 5 logs, or that the game can be paused. Found in the agent playtest of milestone 1. This task first also started the game paused, because the palisade and the hearth took 5 of the 10 starting logs in the first 120 ticks. STEP-46 and STEP-47 remove that loss, so a paused start would only hide a problem that is gone.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestControls: the help text names left click, right click, Space and 1, 2 and 3, the three jobs of a household, and the price of a house taken from HouseCost
- [x] #2 The window shows that text
- [x] #3 The command list of textplay names the price of a house
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add the help text to main.go, with the price from HouseCost, and draw it at the top of the window
2. Name the price of a house and the order of the jobs in the command list of textplay
3. Test both texts
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The job line of textplay also names the order of the three jobs, because the window now shows it.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The top of the window says what left click, right click, Space and 1, 2 and 3 do, names the three jobs of a household and the price of a house. The command list of textplay names the price and the jobs too. Both take the price from HouseCost. go vet and go test pass, and a picture drawn by the real Draw code shows the text.
<!-- SECTION:FINAL_SUMMARY:END -->
