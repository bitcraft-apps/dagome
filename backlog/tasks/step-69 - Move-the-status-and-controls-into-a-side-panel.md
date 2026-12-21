---
id: STEP-69
title: Move the status and controls into a side panel
status: Done
assignee:
  - '@claude'
created_date: '2026-12-21T08:51:40Z'
updated_date: '2026-12-21T08:57:42Z'
labels: []
dependencies: []
documentation:
  - docs/design.md
ordinal: 64000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
With one house on the map the window already draws 14 lines of debug text over the terrain, and the owner finds the game hard to read. The Controls and HUD section of docs/design.md chose a fixed panel at the side of the map that covers no map tile, and the playtest it waited for is recorded. The stocks, palisade, goal, speed, controls and the latest message now stand in that panel. Clicks do the same as before. This first panel also shows whether ebitenui fits, before any button depends on it. The labels at houses, fields and trees stay until later steps.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestPanelLayout: the window is wider than the map, the panel starts at the right edge of the map or beyond, and a click in the panel places no house and no field
- [x] #2 The panel shows logs, grain, palisade progress, the goal with its hold, and the speed; no status or controls text is drawn over the map
- [x] #3 A placement refusal, a hold reset, a field renewal and the win are shown in the panel
- [x] #4 All panel text fits inside the panel at its longest, including the hold reset and the win
- [x] #5 FPS and TPS show only with -stress
- [x] #6 A -picture image shows the panel, and textplay shows the same facts as the window
- [x] #7 The implementation notes say whether ebitenui is used and why
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Widen the window by a fixed panel and keep all map drawing inside the map
2. Draw the status, speed, latest message and controls in the panel with ebitenui
3. Ignore clicks in the panel
4. Show FPS and TPS only with -stress
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
ebitenui v0.7.3 is used. It works with Ebitengine 2.10.7 without changing its version, wraps and lays out the panel text, measures it in a headless test, and draws a -picture frame without its update loop. STEP-70 can add its buttons to the same container. The font is basicfont from golang.org/x/image, because ebitenui needs a font and the debug font is not exported.
House stall labels are now kept inside the map, not the window, so they do not run under the panel.
textplay needs no change: it already prints the status, the notices, the refusals and the help. It has no speed or frame rate.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
The status, speed, controls and latest message stand in a 288 px panel right of the map, and clicks there do nothing. FPS and TPS show only with -stress. Checked with go vet, go test, go run ./balance, -picture images and a live window with 400 walkers at 60 fps.
<!-- SECTION:FINAL_SUMMARY:END -->
