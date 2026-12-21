---
id: STEP-84
title: Lower each harvest to three grain
status: Done
assignee: []
created_date: '2026-12-21T13:15:30Z'
updated_date: '2026-12-21T13:47:01Z'
labels: []
dependencies:
  - STEP-83
ordinal: 79000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The 2026-12-21 player playtest measured a farmer at about 1.6 grain per 1000 ticks (~3 households), and sim confirms 1.27-1.6 grain/1000 (2.5-3.2 households), above STEP-57's 'one farmer feeds about two households' (1.0 grain/1000). Lower HarvestGrain from 4 to 3 so one farmer feeds about 2 households and logs become a real choice: a third farmer house costs 5 logs against the palisade and another woodcutter. Fields stay free and renew automatically because they are work sites and auto-renewal avoids a repeated chore; no field cost is added, so no food dead end is introduced. This builds on the 2000-tick hold: with 10800 ticks and 3 farmers sensible and late won only 20% of seeds. Scripted sensible and late gain a third farmer; woodcutters already fields three farmers after its ring-first duty switch. Balance with hold 2000 and HarvestGrain 3: sensible 85% win (median 51312 ticks, 14m15s), late 80% (55427, 15m24s), woodcutters 100% (43588, 12m06s), fast 45% (36171, 10m03s); ring 95/85/100/45%; no dead ends. Visible: a harvest carries 3 grain and the docs state it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestFarmerYieldsThreeGrain: one harvest adds 3 grain to the granary, and one farmer keeps its own and one other household fed for 60000 ticks while a third goes hungry
- [x] #2 go run ./balance before and after shows no dead ends, all four scripted players finish the ring on seed 1, and the report is compared
- [x] #3 docs/history.md Field and Grain state 3 grain per harvest and docs/design.md describes the updated scripted players
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Lower HarvestGrain to 3 and update the sim comment.
2. Add TestFarmerYieldsThreeGrain covering the 3-grain harvest and the 60000-tick feed ratio; keep balance report tests generic.
3. Give sensible and late scripted players a third farmer.
4. Update docs/history.md Field and Grain, and docs/design.md scripted players.
5. Run go vet, go test, and balance before/after (also with the 2000-tick hold from STEP-83 temporarily applied), then close STEP-84.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Implemented HarvestGrain 3, renamed the feed-ratio test to TestFarmerYieldsThreeGrain with a 3-grain harvest check, gave sensible and late a third farmer, updated docs/history.md Field and Grain and docs/design.md players, and adapted the window test scripts to the lower yield. Verified with go vet ./..., go test -count=1 ./..., and go run ./balance before and after; also checked against STEP-83's 2000-tick hold in a temporary local patch: sensible 85%, late 80%, woodcutters 100%, fast 45% wins, no dead ends, matching the task.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Lowered each harvest to 3 grain so one farmer feeds about two households, and updated the balanced scripted players to three farmers. Verified by TestFarmerYieldsThreeGrain, go vet ./..., go test -count=1 ./..., and balance reports with no dead ends and all four players finishing the ring on seed 1. The report with STEP-83's 2000-tick hold matches the designed 85/80/100/45 win rates. Proof images show grain 13 before and 12 after the same single harvest.
<!-- SECTION:FINAL_SUMMARY:END -->
