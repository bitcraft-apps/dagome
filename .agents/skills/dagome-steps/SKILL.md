---
name: dagome-steps
description: Add the next STEP task to Dagome's backlog with the right scope, test-first acceptance criteria and dependency. Use when the user asks for the next step, a new task, or a feature to be queued; not for bugfixes inside a step in progress.
---

# Dagome steps

`backlog` is not on `PATH`, but the guide printed by
`npx -y backlog.md@1.57.4 instructions task-creation` assumes it is: run each command
it shows as `npx -y backlog.md@1.57.4 <command>`. That guide holds the general
workflow: search for an existing task first, and create one only if none covers
the work.

## Design review

A task that adds or changes a game rule, ware, building or number gets a design
review before it is created. A bug fix that restores the intended rule, a
refactor, a tool and a test do not.

1. Read `docs/design.md`, `docs/history.md`, the open tasks and the constants in
   `sim`. Judge the whole game, not the one change.
2. If the task adds a feature and the last finished milestone has no recorded
   playtest, stop and ask the user to play first.
3. Answer the design review questions in `docs/design.md` with real numbers from
   `sim`, and show the answers to the user. Before proposing several tasks for
   coupled numbers, check whether each task alone leaves `go test ./...` and
   `go run ./balance` passing; group the numbers that must move together.
4. If an answer fails, do not create the task. Propose a smaller or different
   change, or the Later list. The user decides.
5. Put the decision the player gets, and how a shortage is seen and fixed, in the
   task description. When the change can stall the economy, add an acceptance
   criterion with a headless test that the player can recover.

## Write the task

A Dagome step, on top of that guide:

- is one change that a player, a test or, for tooling and infrastructure, a developer
  can observe; when it needs two subsystems,
  create the first half now and the rest later, and the game stays playable
- has an imperative title, without a `STEP-` prefix and without a trailing period
- names its headless test as acceptance criterion #1: `TestName: <observable assertion>`;
  a tooling step names the check that proves it, such as a CI run or a command
- for a behaviour change or a test-hardening task, word criterion #1 so that its
  test fails on the current code or catches the regression; name the starting stock
  or state when the result depends on it, and for a test-hardening task name the
  assertion, not only the fixture or input
- depends on the previous step only when it builds on it
- carries no assignee, labels, priority or due date unless the user gives them

Its description says why the step exists and what changes visibly, never how to
code it; a new task takes no plan, notes or final summary.

    npx -y backlog.md@1.57.4 task create "Chop a log in 60 ticks" \
      -d "The woodcutter chops instantly, so the economy cannot be watched. A chop now takes 60 ticks and the tile loses one wood when it lands." \
      --ac "TestWoodcutter: the tile has TreeWood until tick 60 and TreeWood-1 after" \
      --ac "The woodcutter stands still while chopping" \
      --dep STEP-5

Before reporting, read the task back with `npx -y backlog.md@1.57.4 task view STEP-<n> --plain`
and check the points above. Report the new ID and title; do not start work unless asked.
