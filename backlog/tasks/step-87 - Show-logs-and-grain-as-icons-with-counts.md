---
id: STEP-87
title: Show logs and grain as icons with counts
status: Done
assignee:
  - '@pi'
created_date: '2026-12-21T13:50:28Z'
updated_date: '2026-12-21T14:24:54Z'
labels: []
dependencies:
  - STEP-86
documentation:
  - docs/design.md
ordinal: 82000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
After the goal block, the next wall of text in the always-visible panel is the stock feed: plain logs and grain lines, and a full sentence about hungry farmers and free job changes whenever grain hits zero. Stocks are the numbers the player checks most often while watching the economy, so they belong in the same comfortable icon-and-count style as the goal block: a drawn log icon and a drawn sheaf icon with their counts, and a clear zero-grain warning state instead of the recovery prose. The rest of the panel text stays for later steps.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestStockState: the structured stock state reports the log count and grain count, and flags the zero-grain state so the panel and textplay can show it without reading a sentence
- [x] #2 The panel shows logs and grain as drawn icons with counts, and grain at 0 shows a short warning state; the standing logs line, grain line and recovery prose sentence are gone
- [x] #3 A -picture image shows the stock counters with grain above 0 and the zero-grain warning state
- [x] #4 textplay prints the same stock counts and zero-grain state as the panel in the same order and drops the old stock prose lines
- [x] #5 FPS and TPS still show while stress walkers exist, and all other panel text is unchanged
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add StockState and World.Stocks with logs, grain and zero-grain flag; add TestStockState and update tests that read the old stock lines from Status.
2. Draw log and sheaf icons with counts below the goal block, reserve panel space, show the zero-grain warning state; update panel tests and -picture proofs.
3. Make textplay print the same stock counts and zero-grain state in the same order; update textplay tests and docs/design.md.
4. Run go vet and go test, capture -picture proofs, finalize.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
TestStockState covers the structured stock and zero-grain flag; sim goal tests and main TestPanelFits cover that the stock lines and top recovery sentence leave Status while the selected-house rule stays; textplay TestScreen and TestGrainZeroRecoveryOnScreen cover parity; -picture shows grain above zero and the zero-grain warning; go vet and go test ./... pass.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added StockState and World.Stocks (logs, grain, zero-grain flag). The panel now draws log and sheaf icons with counts below the goal block; grain 0 turns the count red with a warning mark, and the goal hint says to switch a house to farmer. Status no longer prints the log/grain lines or the always-visible recovery sentence, which stays only in the selected-house block. textplay prints the same counts and the zero-grain state. docs/design.md describes the stock readout. go vet ./... and go test ./... pass; -picture images show normal and zero-grain states.
<!-- SECTION:FINAL_SUMMARY:END -->
