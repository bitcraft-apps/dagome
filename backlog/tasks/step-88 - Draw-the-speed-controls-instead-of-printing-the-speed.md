---
id: STEP-88
title: Draw the speed controls instead of printing the speed
status: Done
assignee:
  - '@pi'
created_date: '2026-12-21T13:50:32Z'
updated_date: '2026-12-21T14:26:48Z'
labels: []
dependencies:
  - STEP-86
documentation:
  - docs/design.md
ordinal: 83000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The panel prints "speed 1x" as a text line above the status and spells the speed buttons out as paused, 1x, 2x and 4x. That duplicates state in words and keeps the panel looking like a debug readout. Replace the text line and the word labels with drawn code glyphs in the warm palette (pause bars, one, two and three play marks), with the current speed clearly highlighted, so the speed row reads at a glance like a game control.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestSpeedNoText: the panel text contains no speed line at any of the four speeds, and the current speed button is the only one marked
- [x] #2 The speed row draws code glyphs for pause, 1x, 2x and 4x with no words, and the current speed is visibly highlighted
- [x] #3 A -picture image shows the speed row with the current speed marked at each of the four speeds
- [x] #4 Space and the 1, 2 and 3 keys still change speed as before, and FPS and TPS still show while stress walkers exist
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Drop the speed text line from panelText and add TestSpeedNoText proving no speed line and a single marked speed button; keep key and resume behavior tests.
2. Build the speed buttons with drawn code glyphs (pause bars, one, two and three play marks) instead of word labels and padding, keeping the current-speed highlight; update main tests and docs/design.md.
3. Run go vet and go test, capture -picture proofs at the four speeds, finalize.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
TestSpeedNoText proves no speed panel line, no word label, four distinct drawn glyphs and exactly one marked current button at each speed; TestSpeedButtons still proves speed changes and Space resume. Proof images for paused, 1x, 2x and 4x were rendered through the -picture draw path (a temporary local speed line in a scratch copy, since -picture has no speed command). Other panel text and FPS/TPS unchanged; go vet ./... and go test ./... pass.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Removed the speed text line from panelText and replaced word labels with code-drawn speed glyphs: pause bars and one, two and three play triangles for 1x, 2x and 4x, with the current speed shown by the highlighted button. Space and 1/2/3 behavior is unchanged, FPS/TPS still show for stress walkers, and textplay output is unaffected. docs/design.md describes the drawn speed controls. go vet ./... and go test ./... pass; proof images show the speed row at all four speeds.
<!-- SECTION:FINAL_SUMMARY:END -->
