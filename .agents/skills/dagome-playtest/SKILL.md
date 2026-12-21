---
name: dagome-playtest
description: Run a blind agent playtest of Dagome through textplay, with a player who sees only the screen and a separate reviewer. Use when asked to playtest a milestone as an agent.
---

# Dagome agent playtest

Per `docs/design.md`, the agent playtest has two roles that stay apart: a
**player** who knows only what the screen shows, and a **reviewer** who compares
the frozen player log with the design rules. The agent must never read the repo
or the design docs as the player. That needs a fresh context with only the game
binary, not a promise not to look.

## 1. Prepare the dark room

The orchestrator (the agent with repo access) does this once:

```sh
rm -rf /tmp/dagome-playtest
mkdir -p /tmp/dagome-playtest/player
go build -o /tmp/dagome-playtest/textplay ./textplay
cp /tmp/dagome-playtest/textplay /tmp/dagome-playtest/player/play
```

Nothing else goes in `/tmp/dagome-playtest/player/`: no source, no docs, no
tests, no backlog. The player's working directory is that folder.

Hard isolation is better than soft. If the harness has subagents or a custom
tool, give the player a fresh one with only the ability to run `./play` from
`/tmp/dagome-playtest/player`. If not, a fresh session whose prompt forbids
reading outside that folder is the fallback; say in the report that isolation
was soft.

## 2. Run the player

Start a fresh context with no conversation history. Its prompt is the player
brief below verbatim (add only the goal if the milestone changes it). Do not
include design notes, code, task IDs, or our reasons for any rule.

> You are playing a game about building a gród in the Piast era. Everything
> the game has is in this folder: run `./play` to see the screen and type
> commands. Keep a file `commands.txt` in this folder; append one command per
> line and run `./play < commands.txt`. It replays the whole game from the
> start every time, so the last screen is the current state. `./play -seed N`
> uses another map.
>
> Play the scenario: complete the palisade ring around the stronghold and keep
> a growing number of households fed. The screen shows the goal status, such
> as `goal: households fed 3 (need 4)`, and the palisade count.
>
> You do not have to keep the same pace as a human player. You may append a
> batch of commands at once, and use large waits of many thousands of ticks to
> skip slow stretches. Try at least two seeds. Log incrementally: append to
> `player-log.md` between runs as you go, not only at the end.
>
> Do not read any file outside this folder, do not open the game's source,
> tests, or design docs, and do not use outside knowledge of the rules.
>
> Log in `player-log.md`: for each stretch, the tick, what you tried, what you
> expected, what the screen showed, and what confused you. Keep playing until
> the economy has run for a while after your goal (a few thousand ticks), or
> until you are stuck. End the log with the commands you used and the seeds
> you tried. Do not judge fun, pace or looks.

The player must not review its own play or read `docs/design.md`.

## 3. Run the reviewer

Freeze `player-log.md` and `commands.txt` into a fresh folder, then start a
**separate** fresh context:

```sh
rm -rf /tmp/dagome-playtest/frozen
mkdir -p /tmp/dagome-playtest/frozen
cp /tmp/dagome-playtest/player/player-log.md /tmp/dagome-playtest/player/commands.txt /tmp/dagome-playtest/frozen/
```

Give the reviewer only those frozen copies and `docs/design.md`; it may also
read the repository source read-only to verify a rule, but must judge the
frozen log, not re-play the game.

> Compare this player log with `docs/design.md`. Report the worst problems
> first, naming the tick and what happened, the rule it breaks and a suggested
> fix. Look for dead ends, missing or unclear information, one strategy that
> always wins, and long stretches with nothing to decide. Do not judge fun,
> pace or looks.

## 4. Report

Give the owner: how isolation was enforced, the seeds played, the reviewer's
report, and the log paths under `/tmp/dagome-playtest/`. This is an agent
playtest only; it never counts as the owner's playtest in `docs/design.md`.
Record it there only when the owner asks, and mark it as the agent playtest.
