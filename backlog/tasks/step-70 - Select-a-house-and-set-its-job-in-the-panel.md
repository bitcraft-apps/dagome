---
id: STEP-70
title: Select a house and set its job in the panel
status: Done
assignee: []
created_date: '2026-12-21T08:51:42Z'
updated_date: '2026-12-21T09:25:59Z'
labels: []
dependencies:
  - STEP-69
documentation:
  - docs/design.md
ordinal: 65000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
A click on a house cycles its job, so reaching the wanted job passes through others, and a player cannot look at a house without changing it. The owner chose that a click selects the house and the panel shows its job and why it is stuck, with a button for each job. Rule explanations move out of the permanent text and show only where they matter: a selected house explains its own job.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestSelectHouse: a click on a house selects it and leaves its job unchanged, and choosing a job in the panel sets exactly that job without passing through the others
- [x] #2 The panel shows the job of the selected house, its full stall reason if it has one, and the rule of that job; the selected house is outlined on the map
- [x] #3 A house of any job, when selected, shows how often a household eats
- [x] #4 The panel no longer shows the job rules, the eating rule or the job cycle when no house is selected
- [x] #5 A click on empty land still builds a house, and Esc clears the selection
- [x] #6 A load a worker carries when the job changes is handled as before: it still reaches the stronghold, and palisade logs go back
- [x] #7 The text commands can set a named job and select a house, so -picture can show a selected house, and the textplay help matches
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Replace the job cycle in sim with SetJob, which sets one named job, and add Select
2. Show the selected house, its stall and its rules in the status text; drop the eating rule from it otherwise
3. Click selects a house, Esc clears it, a job button for each job in the panel, an outline on the map
4. Text commands: job X Y JOB and select X Y
5. Update docs/history.md
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
The text commands are now: job X Y JOB, with JOB none, woodcutter, farmer or duty, and select X Y. The old job X Y prints the help.
Setting the job a house already has changes nothing, so it does not reset the work in progress.
ebitenui fires a focused button on Space, which pauses the game, so the job buttons turn that off.
The selection is in sim.World, next to Speed, so the window and textplay show the same text from Status.
Building a house does not change the selection.
Esc was not pressed in a live window: Ebitengine cannot fake a key in a test.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
A click on a house selects it. The panel shows its job, stall reason and rules with a button for each job, and the map outlines it. SetJob replaces the job cycle. Checked with go vet, go test, an unchanged go run ./balance, simulated mouse presses on the buttons and -picture images.
<!-- SECTION:FINAL_SUMMARY:END -->
