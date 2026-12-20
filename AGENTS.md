# Dagome

Dagome is an original real-time strategy game about gród building in the Piast era
(c. 920s–990s). Do not describe it as a clone of another game.

Stack: Go and Ebitengine v2. Run the game with `go run .`, or its text
version for agents with `go run ./textplay`. For a proof image, play the same
commands and save what the window draws:

    printf 'house 34 35\nwait 1500\n' | go run . -picture proof.png

To see what a change of a rule or number does to whole games, compare the output of
`go run ./balance` before and after it.

## Game rules (hard)

- The core is to watch the economy work. Long-term decisions, not fast clicks.
- No flag roads. Carriers walk freely over the land.
- The game must be fun, not only correct. `docs/design.md` defines the core fun, the
  closed MVP scope and the design rules. Read it before you plan or change a game
  rule, ware, building or number. Anything outside its scope goes on its Later list.
- Start with a small economy. Add wares and chains only when the core is fun.
- Hard requirement: mechanics, wares, buildings and chains must be historically
  correct for the Piast era (c. 920s–990s). No anachronisms (for example, no
  rock-salt mines, no coins before c. 995, no water sawmills before the 13th c.).
  Do not build a mechanic that cannot be historically defended. Every game
  element has a section in `docs/history.md` saying what is documented, what is
  inferred and what is invented; invented or simplified parts are marked. Each
  PR that adds or changes an element updates its section.
- Use placeholder shapes (coloured squares and circles) until the gameplay is fun.
- Target: macOS first, Windows later. A 64×64 map with 400 units runs at a steady 60 fps.

## Code rules

- Package `sim` holds all rules of the game. It imports nothing from ebiten or graphics.
  `main.go` only draws.
- `textplay` shows what the window shows and nothing more. A change to what `main.go`
  draws also changes `textplay`.
- The game logic runs headless, so tests can run it.
- Use the engine or a library when it does the job. Do not write it again.
- Add no feature, helper or abstraction that the current step does not need.
- Write code, comments and commit messages in English.

## Process

- One step adds one visible change, at most ~200 hand-written lines, in one commit.
  Lockfiles and generated files do not count.
- A refactor is its own step. So is tooling and infrastructure work.
- Each step adds or updates a headless test for its "done when". A tooling step names
  the check that proves it instead, such as a CI run or a command.
- Before each commit, run `go vet ./...` and `go test ./...`. Both must pass.
- Steps are tracked in Backlog.md (`backlog/`). One task = one step = one commit.
  When the user asks, small steps may share one PR; keep one commit per task, close each
  task in its commit, and list every task in the PR title and body.
  The board of main is published at https://bitcraft-apps.github.io/dagome/backlog/.
- If `backlog` is not on `PATH`, run `npx -y backlog.md@1.57.4 <command>` instead.
  Keep the version the same as in `.github/workflows/pages.yml`; an upgrade is its own step.
- Before you create or rescope a task, read and follow
  `.agents/skills/dagome-steps/SKILL.md`. It holds the design review.
- Acceptance criterion #1 of each task is its headless test, or the check of a tooling step.
- Close the task in the same commit as the code:
  `backlog task edit STEP-n -s Done --check-ac 1 …`.
- The PR title is `STEP-n: <title>` for one task, or `STEP-a, STEP-b: <summary>`
  for a PR that combines tasks.

<!-- BACKLOG.MD GUIDELINES START -->
<!-- backlog.md-instructions-version: 1.57.4 -->
<CRITICAL_INSTRUCTION>

## Backlog.md Workflow

This project uses Backlog.md for task and project management.

**At the beginning of each conversation in this project, run `backlog instructions overview` before answering or taking action. Re-read it only if you have not read it yet in the current conversation.**

Use the overview to decide whether to search, read, create, or update Backlog tasks.

Before task lifecycle actions, read the matching detailed guide:
- `backlog instructions task-creation` before creating or splitting tasks
- `backlog instructions task-execution` before planning, changing status or assignee, adding a plan or implementation notes, or implementing task work
- `backlog instructions task-finalization` before checking acceptance criteria, writing final summaries, or moving tasks to terminal statuses

Use `backlog <command> --help` before running unfamiliar commands. Help shows options, fields, and examples.

Do not edit Backlog task, draft, document, decision, or milestone markdown files directly. Use the `backlog` CLI so metadata, relationships, and history stay consistent.

</CRITICAL_INSTRUCTION>
<!-- BACKLOG.MD GUIDELINES END -->
