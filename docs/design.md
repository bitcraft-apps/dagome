# Game design

This file says what makes Dagome fun, what the MVP holds and how a change is
judged as part of the whole game. `docs/history.md` says what is historically
correct. A gameplay change must fit both.

## Core fun

The player sees that something is stuck, finds out why, changes one thing and
watches the economy flow again.

A feature that weakens this does not go in, even when it works and is
historically correct.

## Game shape

The base game is an open-ended sandbox. A scenario puts a goal on top of it, and
the player can keep building after the goal is met: the win stays, even when the
economy later fails. Enemies, if they ever come, are another mode and not part of
the MVP.

## MVP: "Found the stronghold"

A peaceful scenario. The player wins when, at the same time:

- the palisade ring is complete
- a target number of households has been fed for a set time

The two numbers are open. Set them from balance runs and a playtest, not by
guessing.

**In scope:** wood, fields, eating, the palisade, the goal, and clear signs of
what is stuck and why.

**Later:** everything else, for example more wares and chains, forest regrowth,
fallow fields, seasons, firewood, dues to the ruler, raids and enemies. Firewood
waits for seasons, which give a reason to stock up. One more chain may move into
scope only when a playtest shows that the MVP has too few interesting choices.

Bug fixes, refactors and tools are not features, so the scope does not limit them.

## Controls and HUD

The owner chose this on 2026-12-20 and added the map signs and the rules text on
2026-12-21. It replaces the debug text in the window and is in the MVP scope. The
playtest of milestone 1 is recorded, and the plain HUD was built in STEP-69 to
STEP-72; the goal block, stock icons and drawn speed controls came in STEP-86 to
STEP-88. Pixel art comes after it.

- **Model:** Warcraft 2. A fixed panel at the side of the map holds the stocks, the
  speed and the buttons. It covers no map tile. Windows that open on the map, as in
  Settlers 2, were rejected because they hide the economy the player watches.
- **Build:** click a button such as House, then click the map. Right click or Esc
  cancels. Build mode ends after one placement. A refused placement keeps its reason
  in the panel until the next click on the map or panel action; a click in the panel
  that does nothing keeps it.
- **Goal readout:** the top of the panel shows the goal as a block: the "Found the
  stronghold" header, household pips with an X/Y count, a palisade done/missing
  marker, a hold bar and one hint line. The hint names the first thing that holds the
  goal back, in priority order: won, hold reset, no grain, incomplete palisade, hold
  running, then the fed count. A reset shows for the same notice window as a field
  notice. The bar has no tick or second numbers and the standing rules paragraph is
  gone.
- **Stocks:** the panel shows logs and grain below the goal block as icons with
  counts. An empty granary shows its count in the warning colour with a warning
  mark, and the goal hint says to switch a house to farmer. The recovery sentence
  stays only in the selected-house text when grain is zero, where the rule matters.
- **Speed:** the panel shows pause, 1x, 2x and 4x as drawn glyphs (pause bars and
  one, two and three play marks) with the current speed highlighted. No speed text
  line is printed; Space and the 1, 2 and 3 keys still change speed.
- **Selected house:** a click on a house shows its job and why it is stuck, with a
  button for each job.
- **Selected stronghold or palisade ring tile:** a click shows how much of the
  palisade stands, whether the tile is gate or wall, and how duty builds it.
- **Map signs:** the map shows no words or numbers. A stuck house, or one with no job,
  gets only a "!"; the reason is in the panel when the house is selected. An icon for
  each cause was rejected as hard to read at this size, and a list of all problems in
  the panel because it is a text log again.
- **Rules text:** a rule shows only where it matters, for example the price while House
  is picked. A help screen and hover tooltips were rejected.
- **First version:** only what the rules already allow, drawn as plain shapes.
- **Not in the first version:** destroying a house is a new rule and needs its own
  design review. The playtest shows if it is missed. A build queue makes no sense
  while a house stands as soon as it is paid for.
- **Art:** pixel art in a Piast style, for example carved wood, linen and iron, only
  when the game is fun.
- **Library:** try `ebitenui` before writing our own buttons.

Add no more debug text to the map.

## Design rules

Each rule ends with its source (see Sources) or with *Dagome*, which marks our
own decision.

1. **Start from the feeling, not the feature.** Say what the player should notice,
   decide or feel, then choose the rule that causes it. [MDA] [Fullerton]
2. **Every mechanic adds a decision.** The best answer depends on the situation
   and costs something else. If one choice is always best, or any choice is as
   good as another, change the rule or make the choice automatic. [Meier]
   [Schreiber]
3. **No dead ends.** From every state a player can reach, some action must lead
   back to growth. Spending that creates income locks up for good when the player
   has less than the first purchase costs and nothing else brings income in.
   [Dormans 2011a] for the lock, *Dagome* for the ban.
4. **Know the loops.** For each change, name the loop that makes growth faster and
   what slows it down. A loop can also speed up a collapse. One loop on its own
   tends to have one best strategy. [Dormans 2011b]
5. **A shortage is visible before it hurts, and says why.** The player can see the
   stock, what drains it and what is stuck. Nothing important happens out of
   sight. [Meier] [Colossal Order]
6. **Small whole numbers.** No fractions, big numbers or abstract ratings on
   screen. [Eremite]
7. **Fix the cause, not the symptom.** A balance problem seen in play is a
   symptom. Find the rule or number behind it before adding an exception.
   [Schreiber]
8. **Tune one number at a time** and compare the balance runs before and after.
   *Dagome*
9. **Cut what is not fun.** Work already spent on a feature is no reason to keep
   it. [Meier]

## Checks

| Check | When | Answers |
|---|---|---|
| Design review (`dagome-steps` skill) | before a gameplay task is created | Does it belong, and what does it do to the whole game? |
| Balance runs (`go run ./balance`) | on every pull request | Can the scenario be finished, how long does it take, where does it stall? |
| Agent playtest | after each milestone, before the owner plays | What is broken, unclear or pointless when somebody plays? |
| Playtest by the owner | after each milestone | Is it fun? |

Only the owner's playtest can answer the last question. Passing the others is not
proof of fun.

### Design review

Answer each question in a sentence. One "no", or one answer nobody can give, means
the task is changed or goes to Later.

1. Is it in the MVP scope?
2. Which decision does it add or make more interesting, and what does each choice
   cost?
3. Which bottleneck can it cause? How does the player see it, learn the reason and
   fix it?
4. With every stock at 0 and every worker stalled, can the player still recover?
5. Which existing rates and stocks does it touch, and what happens to them
   together? Work it out with the real numbers from `sim`.

### Balance runs

Scripted players play the scenario without graphics on many generated maps, as
[Dormans 2011a] does to compare strategies. `go run ./balance` plays seeds 1 to 20
for 90000 ticks, 25 minutes at 1x, and prints the report; CI prints it too. The
players are:

- **sensible** builds two woodcutters near trees, then a farmer, stronghold duty and two more farmers
- **late** plays the same, but waits 5000 ticks before the first house
- **woodcutters** builds two woodcutters and two farmers, then waits until he can pay for the whole ring before giving out stronghold duty and switching the second woodcutter to farmer
- **fast** builds as fast as the stock allows, one farmer in about three houses, and ignores the trees

The report measures the palisade ring: the share of maps where it was finished,
the median time to finish it, the share of maps where the scenario goal was won,
the median time to win it, the longest time without the logs for a house, and
the seeds of all dead ends. The times are shown in ticks and in minutes and
seconds at 1x. In a dead end the player can never get a log again: no household can bring one in, whatever its job, and no house
he can pay for would have wood in range. A dead end fails the check, which names
the player, the seed and the tick of the last log so that the game can be
replayed. The report's other numbers are for comparing changes, not targets to
reach.

### Agent playtest

An AI agent plays the scenario through text commands, without graphics. `go run
./textplay` reads one command per line and answers with what the window would show.
The same commands give the same game, so the agent can send its whole list again
with one more command at the end. Two roles stay apart:

1. **The player** knows only what the screen shows a person: the map, the stocks,
   the stall messages and the possible actions. It does not read the code or this
   file. It logs what it tried, what it expected and what confused it.
2. **The reviewer** compares that log with the design rules and reports the worst
   problems first. Each one names the tick and what happened, the rule it breaks
   and a suggested fix.

It looks for dead ends, missing or unclear information, one strategy that always
wins, and long stretches with nothing to decide. It does not judge fun, pace or
looks, and its report never counts as the owner's playtest. The owner decides which
findings become tasks.

### Owner's playtest

Play for 15–20 minutes without looking at the code, then answer:

1. What was the best moment?
2. When were you bored, or waiting with nothing to decide?
3. What got stuck? Could you tell why from the screen alone?
4. Was there a choice you had to think about?
5. Did you want to keep playing at the end?

Write the answers down before talking about fixes. No task that adds a feature
starts until the milestone's playtest is recorded in the table below. Fixes may
go on.

## Milestones

| Milestone | Steps | Playtest |
|---|---|---|
| 1. Food and wood work | STEP-28, STEP-30, STEP-31, STEP-34, STEP-18 | agent: 2026-12-20, no dead ends, recovery holds; unclear goal display and field renewal, grain cheap. owner: 2026-12-20, best moment finishing the palisade; boring so far and too fast, everything too easy; never stuck; choice was whether to keep building woodcutter houses; did not want to keep playing yet (early stage) |

The next milestone is chosen after the playtest.

## Sources

- **[MDA]** R. Hunicke, M. LeBlanc, R. Zubek,
  [MDA: A Formal Approach to Game Design and Game Research](https://users.cs.northwestern.edu/~hunicke/MDA.pdf), 2004.
- **[Dormans 2011a]** J. Dormans,
  [Simulating Mechanics to Study Emergence in Games](https://cdn.aaai.org/ojs/12477/12477-52-16005-1-2-20201228.pdf), 2011.
- **[Dormans 2011b]** J. Dormans,
  [Integrating Emergence and Progression](https://dl.digra.org/index.php/dl/article/download/593/593), 2011.
- **[Schreiber]** I. Schreiber,
  [Game Balance Concepts, Level 1](https://gamebalanceconcepts.wordpress.com/2010/07/07/level-1-intro-to-game-balance/), 2010.
- **[Meier]** S. Meier, "Interesting Decisions", GDC 2012, read through
  [Game Developer's report](https://gamedeveloper.com/design/gdc-2012-sid-meier-on-how-to-see-games-as-sets-of-interesting-decisions).
- **[Fullerton]** T. Fullerton, *Game Design Workshop*, 5th edition, read through
  [a published excerpt](https://gamedeveloper.com/design/book-excerpt-game-design-workshop).
- **[Eremite]** M. Ogłoziński on *Against the Storm*, GDC 2024, read through
  [Game Developer's report](https://www.gamedeveloper.com/production/here-s-how-the-small-team-behind-against-the-storm-kept-project-scope-in-check).
- **[Colossal Order]** *Cities: Skylines II*,
  [Dev Diary: Economy 2.0 Part 1](https://www.paradoxinteractive.com/games/cities-skylines-ii/news/dev-diary-economy-part-one), 2024.

The 15–20 minute session comes from
[TU Munich's playtesting slides](https://www.cs.cit.tum.de/fileadmin/w00cfj/cg/Teaching/WS1819/ComputerGamesLaboratory/playtesting.pdf),
which draw on Fullerton's book.
