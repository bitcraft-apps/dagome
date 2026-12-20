---
id: STEP-35
title: Report how scripted players do on many maps
status: Done
assignee: []
created_date: '2026-12-18T10:29:22Z'
updated_date: '2026-12-20T18:48:56Z'
labels: []
dependencies:
  - STEP-32
  - STEP-33
  - STEP-47
ordinal: 36000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Every step is tested alone, so nothing shows what a change does to the whole game. Firewood and the house price each passed their tests and together made a dead end (STEP-29). One command now lets scripted players play the same maps without graphics and prints how each of them did, so a change can be compared before and after. docs/design.md describes the players and the checks under Balance runs.

The scenario has no goal in the game yet, so the report measures the finished palisade ring for now. Steps that add hunger or a goal add their own number.

A prototype shows what to expect. On seeds 1 to 20 with 10000 ticks, a player who builds near trees could get no more logs on 4 maps (7, 11, 14, 15), all with a carrier stuck with his load (STEP-33). One who builds on the nearest free tile and ignores trees got stuck on 13 maps: the same 4, and 9 more that look like the trap of STEP-30 (not checked one by one). On seed 9 the ring cuts the gate off (STEP-32) and the blocked workers search for a path on every tick: that one map took almost 2 minutes while the other 19 took under a second together. That is why this step waits for STEP-32 and STEP-33.

A dead end here means that the player can never get a log again: no household can still bring a log in, whatever its job, and no house that the stock can pay for would have wood in range. The stock alone does not tell: since STEP-30 and STEP-42 a player on a map without forest keeps 5 or 10 logs and is refused every house that could use them. The report only informs; it fails nothing yet.

Since STEP-47 the palisade rises only while a household is on stronghold duty, so a player must give that job or his ring is never finished. The prototype numbers above are from before STEP-46 and STEP-47.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestBalanceReport: the same maps and players give the same report twice, and a map with no forest in reach of any house is reported as a dead end with its seed
- [x] #2 For each player the report shows the share of maps with a finished ring, the median tick it was finished, the longest time without the logs for a house, and the seeds of all dead ends
- [x] #3 All four players on seeds 1 to 20 for 20000 ticks finish within 60 seconds in CI, and the report is readable in the CI log
- [x] #4 The report covers four players: one who plays sensibly, one who waits 5000 ticks before the first house, one who builds only woodcutters until he can pay for the whole ring, and one who builds as fast as the stock allows; each puts a household on stronghold duty at some point
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. sim: DeadEnd and PalisadeLeft
2. balance: four scripted players and the report
3. Print the report in CI and describe it in docs/design.md
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
A player acts once every 60 ticks: on a map without forest the fast player otherwise searches the whole map for a site on every tick, and one such game takes minutes.

Duty is the last part of each player's plan. On seeds 1 to 20 the fast player gets stuck before it on 6 maps and the woodcutters on 2.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
go run ./balance lets four scripted players play seeds 1 to 20 for 20000 ticks and prints the finished rings, the median tick, the longest time without the logs for a house and the dead ends; CI prints it too, in about 2 seconds. No player hits a dead end today. sim gains DeadEnd and PalisadeLeft; no game rule changes. Checked with go vet, go test and the CI log.
<!-- SECTION:FINAL_SUMMARY:END -->
