---
id: STEP-16
title: Burn firewood in the stronghold
status: Done
assignee: []
created_date: '2026-12-17T19:03:11Z'
updated_date: '2026-12-18T08:47:18Z'
labels: []
dependencies:
  - STEP-12
ordinal: 17000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Logs only pile up, so the stock never falls on its own. The stronghold's hearth and bread oven now burn one log every 60 ticks; the stock and its drain show on screen, and at zero logs the hearth stops. Historically the hearth and oven burning wood is inferred from hearths found in strongholds; the fixed 60-tick rate, the year-round burn without seasons, and burning the same log used for building are invented simplifications, all marked in docs/history.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestFirewood: the stronghold stock drops by 1 every 60 ticks and stops at 0
- [x] #2 go run . shows the log stock falling over time
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add FirewoodTicks and a World.burnFirewood step called from Tick, and a firewoodProgress counter.
2. Add TestFirewood and update existing tests that tick a stocked stronghold to account for firewood.
3. Update docs/history.md (Stronghold, Logs, Firewood).
4. Run go vet ./... and go test ./..., verify the stock falls in the running game, and close STEP-16 in the same commit.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented firewood burning in sim/firewood.go: FirewoodTicks = 60 and World.burnFirewood decrements Stronghold.Logs every 60 ticks and stops at 0. Added TestFirewood in sim/firewood_test.go. Updated existing tests that tick a stocked stronghold (palisade, house, gate, speed) to account for firewood. Updated docs/history.md (Stronghold, Logs, Firewood).

Verified: go vet ./... and go test -count=1 ./... pass. TestFirewood checks the stock drops by exactly 1 every 60 ticks and stays at 0. Built and ran the game; cropped screenshots show the stronghold stock falling 10 -> 7 -> 4 -> 1 while palisade tiles rise. Visual proof: https://files.catbox.moe/ajt8ac.png (10), https://files.catbox.moe/x4osxs.png (7), https://files.catbox.moe/sbu545.png (4), https://files.catbox.moe/9c531i.png (1).
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The stronghold now burns 1 log every 60 ticks as firewood in its hearth and bread oven and stops at zero logs. Added FirewoodTicks, World.firewoodProgress and burnFirewood called from Tick; added TestFirewood and adjusted existing tests for the new drain; updated docs/history.md for Stronghold, Logs and Firewood with the invented simplifications marked. go vet ./... and go test -count=1 ./... pass; the running game shows the log stock falling over time from 10 to 1 within seconds.
<!-- SECTION:FINAL_SUMMARY:END -->
