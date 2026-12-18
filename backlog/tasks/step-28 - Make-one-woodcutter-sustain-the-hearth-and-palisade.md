---
id: STEP-28
title: Make one woodcutter sustain the hearth and palisade
status: Done
assignee:
  - '@szymon'
created_date: '2026-12-18T08:50:50Z'
updated_date: '2026-12-18T11:04:37Z'
labels: []
dependencies:
  - STEP-16
  - STEP-29
ordinal: 29000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
With STEP-16 firewood the stronghold burns one log every 60 ticks while one woodcutter hauls about one log every 92 ticks, and the palisade spends 2 logs per tile from the same stock. The hearth stops at 5 logs, the price of a house (STEP-29), but a palisade tile needs 7 logs in stock. With one house the stock stays between 5 and 6, so the palisade stalls and one woodcutter never finishes the ring. A player who places one woodcutter should be able to finish the palisade ring while the hearth keeps burning. Any changed invented rate is marked in docs/history.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestOneWoodcutterPalisade: a stronghold with one woodcutter finishes its palisade ring while the hearth burns
- [x] #2 go run . shows one placed house finishing the palisade ring while the log stock stays readable
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Change FirewoodTicks from 60 to 120 so one woodcutter outpaces the hearth while the palisade keeps its 5-log reserve.
2. Add TestOneWoodcutterPalisade: one placed woodcutter finishes the palisade ring while the hearth burns.
3. Update firewood-coupled palisade and gate test expectations and docs/history.md firewood rates.
4. Run go vet ./... and go test ./..., then check go run . with one placed house and capture visual proof.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
FirewoodTicks slowed from 60 to 120 so one woodcutter (~92 ticks/log) leaves a surplus for the palisade while the hearth keeps burning. Added TestOneWoodcutterPalisade and updated firewood-coupled palisade/gate expectations plus docs/history.md. go vet ./... and go test -count=1 ./... pass. Verified go run . on seed 1: placed one woodcutter at tile 29,32, speed 4x, ring completed with stock readable (logs 5-7, 23 firewood burns).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The stronghold hearth now burns one log every 120 ticks instead of 60, so one woodcutter produces a small surplus that raises the palisade ring while the hearth keeps burning and the stock stays between 5 and 7 logs. Added TestOneWoodcutterPalisade and updated palisade/gate test expectations and docs/history.md rates. go vet ./... and go test -count=1 ./... pass; go run . on seed 1 with one placed woodcutter finished the ring at 4x with logs readable.
<!-- SECTION:FINAL_SUMMARY:END -->
