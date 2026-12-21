---
id: STEP-70
title: Select a house and set its job in the panel
status: To Do
assignee: []
created_date: '2026-12-21T08:51:42Z'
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
- [ ] #1 TestSelectHouse: a click on a house selects it and leaves its job unchanged, and choosing a job in the panel sets exactly that job without passing through the others
- [ ] #2 The panel shows the job of the selected house, its full stall reason if it has one, and the rule of that job; the selected house is outlined on the map
- [ ] #3 A house of any job, when selected, shows how often a household eats
- [ ] #4 The panel no longer shows the job rules, the eating rule or the job cycle when no house is selected
- [ ] #5 A click on empty land still builds a house, and Esc clears the selection
- [ ] #6 A load a worker carries when the job changes is handled as before: it still reaches the stronghold, and palisade logs go back
- [ ] #7 The text commands can set a named job and select a house, so -picture can show a selected house, and the textplay help matches
<!-- AC:END -->
