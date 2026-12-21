---
id: STEP-66
title: Say which wood a woodcutter chops
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-21T06:42:06Z'
updated_date: '2026-12-21T08:37:28Z'
labels: []
dependencies: []
ordinal: 61000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In the agent playtest the woodcutter at 34,35 walked to 33,30 and left the forest at 36,34 beside his house, and the player thought the rule was broken. A woodcutter chops the wood within WorkRange of his house that is nearest to where he stands, which after each delivery is the stronghold. Only his first trip starts at the house, so it goes to the wood nearest the house. The controls help now says where he goes after each delivery, so the player can place woodcutters on purpose.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestWoodcutterHelp: the controls help says a woodcutter chops the wood nearest the stronghold within sim.WorkRange tiles of his house
- [x] #2 The window and textplay show the same help
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add the woodcutter line to the controls of the window and to the help of textplay, starting with "after each delivery"
2. Add TestWoodcutterHelp to both packages
3. Say it in the Woods section of docs/history.md
4. Check the picture of the window and the textplay output
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The task said the wood nearest the stronghold, but on map 1 the first trip of the woodcutter at 34,35 goes to 36,34, nearest his house; the later ones go to 33,31 and 33,30. So the help starts with "after each delivery". The same commands in the window (-picture) and in textplay show the same sentence, and go run ./balance prints the same report as before.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The controls of the window and the help of textplay now say: after each delivery a woodcutter chops the wood nearest the stronghold within 6 tiles of his house. Only the text changes. TestWoodcutterHelp checks it in both packages and fails without the change; go vet ./... and go test ./... pass.
<!-- SECTION:FINAL_SUMMARY:END -->
