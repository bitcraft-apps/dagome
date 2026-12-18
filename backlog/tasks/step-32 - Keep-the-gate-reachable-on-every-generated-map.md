---
id: STEP-32
title: Keep the gate reachable on every generated map
status: To Do
assignee: []
created_date: '2026-12-18T09:30:59Z'
updated_date: '2026-12-18T09:31:31Z'
labels: []
dependencies:
  - STEP-15
ordinal: 33000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
On some maps water lies next to the palisade ring, so the complete ring cuts the stronghold off: on 8 of the seeds 1 to 100 (7, 9, 44, 45, 63, 75, 92 and 93) it reaches only 5 to 8 tiles and no load can be delivered. On 3 more (46, 84 and 99) a pocket of 4 or 5 tiles is cut off. The game always uses seed 1, which is not affected, so this matters once maps vary. The stronghold now always stands where its gate stays connected to the rest of the land.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 TestGateReachable: on each of the seeds 1 to 100, once the ring is complete, the stronghold has a path to every tile where a house can be placed
- [ ] #2 TestStrongholdPosition: on the game map the stronghold still stands at (31,31)
<!-- AC:END -->
