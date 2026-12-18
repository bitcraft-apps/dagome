---
id: STEP-34
title: Let farmers start a new field when one wears out
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-18T10:13:39Z'
updated_date: '2026-12-18T11:51:57Z'
labels: []
dependencies:
  - STEP-17
  - STEP-31
ordinal: 35000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A field wears out after 3 harvests, about 1850 ticks or 31 seconds at normal speed, and the player has to place the next one by hand. With four farmers that is a click about every 8 seconds, which goes against long-term decisions over fast clicks, and it gets worse as the settlement grows. The click is no decision either: a field is free and the worn-out tile can be tilled again at once, so placing a new one is always right. When a farmer wears out a field, his household now tills a new one by itself, on the free grass tile nearest to the house other than the tile just worn out. The player still places the first field and decides how many households farm and where they live.

The new field goes next to the house and not next to the old field, because fields that follow the old one wander off: in a prototype they ended up to 8 tiles away and one farmer brought in 135 grain in 20000 ticks instead of 140 to 145. Distance still matters: a farmhouse 20 tiles from the stronghold brought in 120.

Moving to fresh land when a field is exhausted fits the shifting farming already described in docs/history.md. That the household picks the tile, and tills it at once with no work, is invented and marked there. Letting worn-out land rest stays out of scope (Later in docs/design.md).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestFarmerRenewsField: after the player places one field, a farmer household keeps bringing in harvests for 20000 ticks with no further input, and each new field lies on another tile than the one just worn out
- [x] #2 TestFarmerRenewsField: with no free grass tile left the house reports 'no field', and the household farms again once a field can be placed
- [x] #3 A household that has switched to woodcutting starts no new field
- [x] #4 go run . shows a worn-out field replaced by a new one next to the farmer's house without a click
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add automatic renewal when a farmer wears out a field: pick nearest free grass tile to the house, excluding the just-worn tile, and place a field there.
2. Add TestFarmerRenewsField covering continuous harvests over 20000 ticks, tile change per renewal, 'no field' stall and recovery, and woodcutter no-renewal.
3. Update docs/history.md Field section and check docs/design.md.
4. Run go vet and go test, then visual check.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented renewal in sim/field.go: on the third harvest the worn field is deleted and renewField places a field on the free grass tile nearest the house via checkFree and PlaceField, excluding the worn tile. Added TestFarmerRenewsField in sim/field_renew_test.go (20000-tick harvest continuity, tile changes, no-free-tile stall and recovery, woodcutter no renewal) and updated TestFieldHarvest for the renewed field. Updated docs/history.md Field section.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Farmers now till a new field by themselves when one wears out, choosing the free grass tile nearest their house other than the worn tile. Verified with new TestFarmerRenewsField, updated TestFieldHarvest, go vet ./..., go test ./..., and a manual go build/run visual check showing the field move next to the house after 3 harvests with grain 15 and no further click.
<!-- SECTION:FINAL_SUMMARY:END -->
