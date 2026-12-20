---
id: STEP-50
title: Work every placed field before tilling a new one
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-20T20:06:57Z'
updated_date: '2026-12-20T20:26:44Z'
labels: []
dependencies: []
ordinal: 48000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
In an agent playtest on seed 1 the player placed two fields, 28,33 and 29,33, for one farmer household at 34,33. When 29,33 wore out, the household tilled a new field at 34,32 beside the house instead of moving to 28,33, and kept renewing fields beside the house for the rest of the run while 28,33 stood at harvests left 3 for over 5000 ticks. The placed field was never worked and nothing on screen said why. A household now works the free fields that stand before tilling a new one, and still renews a field beside the house when none is left.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestFarmerUsesPlacedFields: with two fields placed for one farmer household, both bring in harvests and no new field is tilled while a placed field still stands
- [x] #2 TestFarmerRenewsField: after the last placed field wears out, the household still tills a new field near its house and keeps harvesting for 20000 ticks
- [x] #3 go run . shows the second placed field worked after the nearer one wears out instead of a new field beside the house
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Change field renewal so a farmer household works free fields already placed before tilling a new one, and still renews beside the house when no free field stands.
2. Add TestFarmerUsesPlacedFields for two placed fields; keep TestFarmerRenewsField covering renewal.
3. Update the Field section in docs/history.md.
4. Run go vet ./..., go test ./..., and check go run . behaviour.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Changed farm() in sim/field.go so when a field wears out the farmer claims the next free placed field before hauling the grain, and tills a new field near the house only when no free field stands. Claiming the target immediately closes the race found in review where two farmers wearing fields in the same tick both picked the same spare field and one stalled with "no field" forever. renewField now returns the tilled tile and whether it succeeded. Added TestFarmerUsesPlacedFields (two placed fields both worked, no new field while far stands, renewal after both wear out) and TestFarmersSharePlacedFields (two farmers, three placed fields, no "no field" stall over 20000 ticks; fails on the previous commit at tick 1948). Updated TestFieldHarvest and the Field section in docs/history.md. TestFarmerRenewsField still covers renewal after the last field wears out. Verified go vet ./..., go test ./..., go run ./balance (unchanged from main: sensible 100% median 2421, late 100% 7461, woodcutters 90% 2142, fast 55% 2115, no dead ends), textplay on seed 1 where field 28,33 is now worked instead of a new field beside the house, and go run . -picture producing a PNG.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A farmer household now works free fields already placed before tilling a new one, and still renews a field beside its house when none is left. When a field wears out the next field is claimed at once so two households cannot stall contesting the same spare field. Verified with TestFarmerUsesPlacedFields, TestFarmersSharePlacedFields (fails on the prior commit), TestFarmerRenewsField, go vet ./..., go test ./..., go run ./balance, textplay and a go run . picture.
<!-- SECTION:FINAL_SUMMARY:END -->
