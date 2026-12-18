---
id: STEP-21
title: Clear the placement error when a placement succeeds
status: Done
assignee: []
created_date: '2026-12-18T07:53:09Z'
updated_date: '2026-12-18T09:18:15Z'
labels: []
dependencies: []
ordinal: 22000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A placement error stays on screen for its full two seconds even after a successful placement, so a player who retries in that window still sees the old refusal; for example, after a "not enough logs" refusal, placing a house on a valid tile leaves the refusal message visible. A successful placement now clears the message at once. This is UI feedback, not a game element, so docs/history.md needs no entry.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestPlaceMessage: a refused placement sets an error message and a later successful placement clears it
- [x] #2 go run . clears the refusal message after a valid house placement
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Move the click's placement and its message into a place method on game in main.go; clear the message when PlaceHouse succeeds.
2. Add TestPlaceMessage in main_test.go: a refusal sets the message, a later valid placement clears it.
3. Run the game and check that the refusal disappears after a valid placement.
<!-- SECTION:PLAN:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A successful house placement now hides the last placement error at once. The click handler calls a new place method on game, so TestPlaceMessage covers it without a window. Verified with go vet, go test and frames captured from the running game loop before and after the fix; the test driver called place directly instead of sending a mouse click.
<!-- SECTION:FINAL_SUMMARY:END -->
