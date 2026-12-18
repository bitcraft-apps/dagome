---
id: STEP-11
title: Call the woodcutter hut a house
status: Done
assignee: []
created_date: '2026-12-17T19:02:22Z'
updated_date: '2026-12-18T06:46:43Z'
labels: []
dependencies:
  - STEP-10
ordinal: 12000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A lone woodcutter hut in the forest has no 10th c. source, while dwellings in open settlements do. The building is now a house in an open settlement where a woodcutter household lives and works the surrounding woods. Refactor only: same placement and chopping. Update docs/history.md to record the house as inferred and list its invented parts.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestPlaceHouse: placement on forest, water, the stronghold, another house or outside the map is refused
- [x] #2 go run . shows houses and plays as before; docs/history.md records the house as inferred with its invented parts
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Rename Hut/PlaceHut/Huts to House/PlaceHouse/Houses in sim and main; rename the placement test to TestPlaceHouse.
2. Update docs/history.md House section to inferred and list invented parts; fix hut references in Woods and Logs.
3. Run go vet ./... and go test ./...; verify the game still runs.
4. Close STEP-11 in the same commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Verified: TestPlaceHouse passes (grass accepted; forest, water, stronghold, another house and outside the map refused). go vet ./... and go test ./... pass. Built game starts and runs normally. docs/history.md House is inferred with invented parts listed.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Renamed the woodcutter hut to a house across sim, main and tests (Hut/House, PlaceHouse, Houses, HouseKind, TestPlaceHouse) with the same placement and chopping behavior. Updated docs/history.md: House is now inferred, its invented parts are listed, and references in Woods and Logs use house. go vet ./... and go test ./... pass; the built game starts and runs.
<!-- SECTION:FINAL_SUMMARY:END -->
