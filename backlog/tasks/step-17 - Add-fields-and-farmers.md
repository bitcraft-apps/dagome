---
id: STEP-17
title: Add fields and farmers
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-17T19:03:12Z'
updated_date: '2026-12-18T09:20:16Z'
labels: []
dependencies:
  - STEP-12
ordinal: 18000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The settlement has no food. A field can be placed on free grass; it yields grain for 3 harvests and then turns back to grass. Each house's household has a job the player sets, woodcutter or farmer; a farmer household works the nearest field and carries each harvest to the stronghold granary, and the grain stock shows on screen. Shifting fields that are abandoned after a few harvests are inferred from early Piast farming; the 3-harvest count and the rates are invented, marked in docs/history.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestFieldHarvest: a farmer household harvests grain into the stronghold, the field yields 3 harvests and then turns to grass, and a woodcutter household stays a woodcutter
- [x] #2 go run . places a field, sets a house's job, and shows the grain stock
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. sim/field.go: Field with 3 harvests, World.Fields, PlaceField on free grass, farmer work at the nearest field, removal after the last harvest.
2. sim/house.go: share the free-tile check, add the Farmer job and SwitchJob, let a worker carry a log or grain.
3. Stronghold.Grain next to the logs.
4. main.go: right click places a field, left click on a house switches its job, the stock shows logs and grain.
5. TestFieldHarvest first; update docs/history.md and mark invented rates.
6. go vet, go test, run the game, fresh-context simplify and review, draft PR.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Invented rates: 600 ticks of work and 5 grain per harvest. Fields are free. Controls: right click places a field, left click on a house switches its job. A household that switches jobs with a load delivers it first. A farmer works the field nearest to his house at any distance; several farmers can share a field.

Verified: go vet ./... and go test ./... pass, including TestFieldHarvest and TestSwitchJobDeliversLoad. Ran the game with scripted clicks in a temporary build that is not committed: placed two houses and a field, switched one house to farmer, a house on the field was refused with 'a field lies here', the stock rose to 5 and then 15 grain, the field turned back to grass and the house showed 'no field'.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A field can be placed on free grass and yields 3 harvests before it turns back to grass. Each house has a job, woodcutter or farmer, that a click switches. A farmer carries each harvest to the stronghold, which shows its grain next to its logs. TestFieldHarvest covers the chain, and docs/history.md marks the rates as invented. Nothing eats grain yet; that is STEP-18.
<!-- SECTION:FINAL_SUMMARY:END -->
