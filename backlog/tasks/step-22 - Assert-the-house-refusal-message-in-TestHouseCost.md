---
id: STEP-22
title: Assert the house refusal message in TestHouseCost
status: To Do
assignee: []
created_date: '2026-12-18T07:53:10Z'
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
- [ ] #1 TestHouseCost: a refusal with fewer than 5 logs returns an error that names the 5-log house cost
<!-- AC:END -->
