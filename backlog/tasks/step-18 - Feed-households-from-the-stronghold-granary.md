---
id: STEP-18
title: Feed households from the stronghold granary
status: To Do
assignee: []
created_date: '2026-12-17T19:03:13Z'
labels: []
dependencies:
  - STEP-17
ordinal: 19000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Grain only piles up, so the stronghold needs people to feed. The stronghold is the lord's seat: harvests render grain to its granary and every house's household eats 1 grain from it on a timer; with 0 grain a household stops working and its house shows 'no grain'. Households keeping their own stores was the ordinary picture, so the shared granary fed by renders is an inferred simplification, marked in docs/history.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestEating: a household takes 1 grain from the granary on its timer, and with 0 grain it stops working and the house reports 'no grain'
- [ ] #2 go run . shows a house stalling with 'no grain' when the granary is empty
<!-- AC:END -->
