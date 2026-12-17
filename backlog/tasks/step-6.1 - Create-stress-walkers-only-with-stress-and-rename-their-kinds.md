---
id: STEP-6.1
title: Create stress walkers only with -stress and rename their kinds
status: Done
assignee: []
created_date: '2026-12-17T16:22:07Z'
updated_date: '2026-12-17T16:22:15Z'
labels: []
dependencies:
  - STEP-6
parent_task_id: STEP-6
ordinal: 7000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
NewWorld always made 400 stress walkers and main.go hid them without -stress. Step 7 needs a real carrier, so the stress kinds give up the name Carrier. Refactor only: no visible change without -stress.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestNewWorldHasNoWalkers: NewWorld(seed) has 0 walkers; the walker tests and BenchmarkTick600 call AddStressWalkers and pass with the same results
- [x] #2 go run . looks and plays as before; go run . -stress shows the walkers as before
<!-- AC:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
NewWorld makes no walkers; AddStressWalkers adds the 300 StressUnit and 100 StressCarrier walkers with the same RNG use, and main.go calls it only with -stress.
<!-- SECTION:FINAL_SUMMARY:END -->
