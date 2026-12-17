---
name: dagome-steps
description: Add the next STEP task to Dagome's backlog with the right scope, test-first acceptance criteria and dependency. Use when the user asks for the next step, a new task, or a feature to be queued; not for bugfixes inside a step in progress.
---

# Dagome steps

A step is one visible change, one commit, one PR, at most ~200 hand-written lines.
Never create a task for a chain, a plan, or code that already fits in the current step.

## 1. Search first

The `backlog` command is not on `PATH`; always call it through npx:

    npx -y backlog.md task list --status "To Do" --plain
    npx -y backlog.md search "<keywords>" --plain

If a task already covers the work, refine that task instead of adding one.
Read `npx -y backlog.md instructions task-creation` once per session before writing.

## 2. Scope the step

- Name the one change a player or test can observe.
- If it needs two subsystems, split it into a step now and the rest later; the
  current step must stay playable.
- Respect the hard rules: placeholder shapes, historical sources, no anachronisms,
  `sim` stays free of ebiten.
- Pick the previous step as the dependency when the new one builds on it, not by
  default.

## 3. Write the task

The title is imperative and has no `STEP-` prefix and no trailing period.
The description says why the step exists and what changes visibly; it is not a
code plan. Do not pass `--plan`, `--notes` or `--final-summary` at creation.

Acceptance criterion #1 is always a headless test, written as
`TestName: <observable assertion>`. Further criteria are player-visible facts,
never "add a function".

    npx -y backlog.md task create "Chop a log in 60 ticks" \
      -d $'The woodcutter chops instantly, so the economy cannot be watched. \
    The chop takes 60 ticks and the tile loses one wood when it lands.' \
      --ac "TestWoodcutter: the tile has TreeWood-1 until tick 60 and TreeWood-2 after" \
      --ac "The woodcutter stands still while chopping" \
      --dep STEP-5

Omit assignee, labels, priority and due date unless the user gives them.
Let Backlog assign the ordinal.

## 4. Check the result

Read it back with `npx -y backlog.md task view STEP-<n> --plain` and confirm:
one visible change, AC #1 names a test, the dependency is right, and the task
would fit in one commit. Report the new ID and title; do not start work unless asked.
