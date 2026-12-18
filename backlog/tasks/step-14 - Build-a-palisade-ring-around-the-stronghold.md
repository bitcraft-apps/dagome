---
id: STEP-14
title: Build a palisade ring around the stronghold
status: Done
assignee: []
created_date: '2026-12-17T19:03:00Z'
updated_date: '2026-12-18T08:23:50Z'
labels: []
dependencies:
  - STEP-12
ordinal: 15000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The stronghold has no wall. A 12-tile palisade ring around its 2x2 tiles is raised one segment at a time while the stronghold has logs, costing 2 logs per tile (24 for the full ring) and skipping water tiles. The wall appears tile by tile on screen. The automatic build, tile count and price are invented, marked in docs/history.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestPalisade: after the stronghold holds enough logs for 24 tiles the full land ring is walled and the stock is spent, tile by tile
- [x] #2 go run . shows the palisade growing around the stronghold
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add Palisade state and build rule to sim: 12-tile land ring around the stronghold, 2 logs per tile, one segment per 60 ticks while logs last, skipping water.
2. Tick the build from World.Tick and add TestPalisade covering tile-by-tile growth, full land ring, spent stock, skipped water and paused build without logs.
3. Draw built palisade tiles around the stronghold in main.go.
4. Update docs/history.md (Palisade and related sections) marking automatic build, 12 tiles, 2 logs per tile and 60 ticks per segment as invented.
5. Run go vet, go test, capture visual proof, close STEP-14 in the same commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Verified: TestPalisade passes (full 12-tile land ring built tile by tile with 2 logs spent per tile, water tiles skipped, build waits below 2 logs); TestSpeed compares palisade state; TestWoodcutter and TestHaulLogs isolate their log stocks from palisade spending; go vet ./... and go test ./... pass. Built and ran the game; visual proof screenshots show 2 palisade tiles early and 5 tiles after the starting 10 logs are spent.

Review pass 1 fixes: palisade tiles now draw under the stronghold log count so the stock stays readable; PlaceHouse refuses tiles in the planned palisade ring so a house and wall cannot share a tile (test added in TestPlaceHouse, House section updated in docs/history.md). Re-ran go vet ./... and go test ./...; recaptured visual proof showing 1 tile/8 logs early and 5 tiles/0 logs after the starting stock is spent.

Review pass 2 fixes: TestPlaceHouse now uses grass ring tile (1,1) so the palisade-ring refusal is actually exercised; House In game text notes placement outside the stronghold and palisade ring. Re-ran go vet ./... and go test ./....
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Strongholds now raise a 12-tile palisade ring automatically around their 2x2 tiles while they have logs: 2 logs per tile, 60 ticks per tile, water tiles skipped, and logs spent only when a segment is raised. Added Palisade state and build rule in sim, TestPalisade covering tile-by-tile growth, water skipping and waiting without logs, palisade drawing in main.go, and updated docs/history.md marking the automatic build, 12 tiles, price and build time as invented. go vet ./... and go test ./... pass; visual proof shows the ring growing on screen.
<!-- SECTION:FINAL_SUMMARY:END -->
