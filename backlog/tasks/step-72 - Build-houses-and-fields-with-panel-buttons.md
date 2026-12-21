---
id: STEP-72
title: Build houses and fields with panel buttons
status: Done
assignee: []
created_date: '2026-12-21T08:51:47Z'
updated_date: '2026-12-21T10:29:18Z'
labels: []
dependencies:
  - STEP-71
documentation:
  - docs/design.md
ordinal: 67000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Any click on empty land spends logs on a house, and only a permanent help text tells the player that a right click places a field. The owner chose Warcraft 2 controls: pick a building in the panel, then click the map. The price and the placement rules show only while that building is picked, so the permanent controls text can go.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestBuildMode: a left click on empty land builds nothing until House or Field is picked, then places that one thing and leaves build mode
- [x] #2 A refused placement shows its reason in the panel and stays in build mode
- [x] #3 Right click or Esc cancels build mode and places nothing
- [x] #4 While House is picked the panel shows its price in logs, and while Field is picked it shows how farmers use and renew fields
- [x] #5 The speed can be set with panel buttons as well as with Space, 1, 2 and 3
- [x] #6 The permanent controls text is gone, and the textplay help still explains its own commands
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Window: House and Field buttons pick a building; a click on the map places it and ends build mode; right click or Esc cancels
2. Show the price or the field rule in the panel only while that building is picked; drop the permanent controls text
3. Speed buttons that share one function with the keys
4. sim exports the field rule, so the panel, a farmer house and the textplay help say the same
5. Update docs/history.md

Choices made before the build:
- While a building is picked, a click on a house or field is a refused placement, not a selection.
- The first Esc cancels build mode, the next one clears the selection. A right click cancels anywhere in the window and does nothing outside build mode.
- How long a refusal stays is left to STEP-74.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
How long a refusal stays is unchanged at 2 seconds; STEP-74 covers it.
With the controls text gone, only the picked building says that Esc cancels. Nothing on screen names Space, 1, 2, 3 or that Esc clears a selection.
Keys were not pressed in a live window: Ebitengine cannot fake a key in a test. The tests call the function that Esc calls.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
House and Field buttons pick a building, and one click on the map places it. The panel shows the price or the field rule only then. Right click or Esc cancels. Speed buttons join the keys, and the permanent controls text is gone. Checked with go vet, go test, an unchanged go run ./balance, and simulated mouse presses through the UI library with pictures.
<!-- SECTION:FINAL_SUMMARY:END -->
