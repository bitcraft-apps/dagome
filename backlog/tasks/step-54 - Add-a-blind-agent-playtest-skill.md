---
id: STEP-54
title: Add a blind agent playtest skill
status: Done
assignee:
  - '@sgraczyk'
created_date: '2026-12-20T20:55:43Z'
updated_date: '2026-12-20T20:59:54Z'
labels: []
dependencies: []
ordinal: 50000
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The milestone 1 agent playtest ran in a session that had already read the source and design notes, so it was not blind. A project skill now runs the agent playtest in two fresh contexts: a player given only the textplay binary in an empty temp folder and a separate reviewer comparing the frozen player log with docs/design.md. It never counts as the owner playtest. The milestone 1 agent and owner playtest answers from 2026-12-20 are recorded in docs/design.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Check: building textplay and copying only the binary to a temp folder, then running ./play -seed 2 there, prints the help and starting screen; go vet ./... and go test ./... pass
- [x] #2 .agents/skills/dagome-playtest/SKILL.md has a matching name and description, the player brief that forbids reading source, tests or design docs, command replay with ./play < commands.txt and -seed, and a separate reviewer pass over the frozen log and docs/design.md
- [x] #3 The skill says the run is an agent playtest and never counts as the owner playtest
- [x] #4 docs/design.md milestone 1 Playtest records the 2026-12-20 agent playtest findings and the owner's five answers
<!-- AC:END -->

## Implementation Plan

<!-- SECTION:PLAN:BEGIN -->
1. Add the dagome-playtest skill with dark-room setup, player brief and separate reviewer pass.
2. Record the milestone 1 agent and owner playtest answers in docs/design.md.
3. Verify the temp-dir wrapper check and go vet/go test, then commit and open the PR.
<!-- SECTION:PLAN:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Restored the stashed skill file and design.md playtest record. Check ran: built textplay, copied only the binary as play into /tmp/dagome-playtest/player, confirmed the folder holds only play, and ./play -seed 2 printed the help and starting screen. go vet ./... and go test ./... pass. No game code or history elements changed.

Review pass 1 required fixes: clarified that the reviewer gets the frozen log copies and docs/design.md as task inputs and may read repo source read-only to verify rules; the dark-room setup now removes /tmp/dagome-playtest/player before copying so a second run starts clean. Also clarified the palisade count is shown while the fed-household target is not, and named /tmp/dagome-playtest/frozen/ for the frozen copies.

Review pass 2 required fix: dark-room setup now removes /tmp/dagome-playtest and creates the player folder before go build, so a first run works. Frozen log copies clear and recreate /tmp/dagome-playtest/frozen with explicit commands. Re-ran the clean dark-room check successfully.
<!-- SECTION:NOTES:END -->

## Final Summary

<!-- SECTION:FINAL_SUMMARY:BEGIN -->
Added the dagome-playtest skill for a blind two-role agent playtest (dark-room temp folder with only the textplay binary, player brief, separate reviewer over the frozen log and docs/design.md) and recorded the 2026-12-20 milestone 1 agent and owner playtest answers in docs/design.md.
<!-- SECTION:FINAL_SUMMARY:END -->
