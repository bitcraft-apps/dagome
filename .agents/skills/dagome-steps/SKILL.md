---
name: dagome-steps
description: Add the next STEP task to Dagome's backlog with the right scope, test-first acceptance criteria and dependency. Use when the user asks for the next step, a new task, or a feature to be queued; not for bugfixes inside a step in progress.
---

# Dagome steps

`backlog` is not on `PATH`, but the guide printed by
`npx -y backlog.md instructions task-creation` assumes it is: run each command
it shows as `npx -y backlog.md <command>`. That guide holds the general
workflow: search for an existing task first, and create one only if none covers
the work.

A Dagome step, on top of that guide:

- is one change a player or a test can observe; when it needs two subsystems,
  create the first half now and the rest later, and the game stays playable
- has an imperative title, without a `STEP-` prefix and without a trailing period
- names its headless test as acceptance criterion #1: `TestName: <observable assertion>`
- depends on the previous step only when it builds on it
- carries no assignee, labels, priority or due date unless the user gives them

Its description says why the step exists and what changes visibly, never how to
code it; a new task takes no plan, notes or final summary.

    npx -y backlog.md task create "Chop a log in 60 ticks" \
      -d "The woodcutter chops instantly, so the economy cannot be watched. A chop now takes 60 ticks and the tile loses one wood when it lands." \
      --ac "TestWoodcutter: the tile has TreeWood until tick 60 and TreeWood-1 after" \
      --ac "The woodcutter stands still while chopping" \
      --dep STEP-5

Before reporting, read the task back with `npx -y backlog.md task view STEP-<n> --plain`
and check the points above. Report the new ID and title; do not start work unless asked.
