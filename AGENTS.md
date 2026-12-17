# Dagome

Dagome is an original real-time strategy game about gród building in the Piast era
(c. 920s–990s). Do not describe it as a clone of another game.

Stack: Go and Ebitengine v2. Run the game with `go run .`.

## Game rules (hard)

- The core is to watch the economy work. Long-term decisions, not fast clicks.
- No flag roads. Carriers walk freely over the land.
- Start with a small economy. Add wares and chains only when the core is fun.
- Each ware, building and chain has a historical source. Mark invented parts.
  No anachronisms (for example, no rock-salt mines, no coins before c. 995).
- Use placeholder shapes (coloured squares and circles) until the gameplay is fun.
- Target: macOS first, Windows later. A 64×64 map with 400 units runs at a steady 60 fps.

## Code rules

- Package `sim` holds all rules of the game. It imports nothing from ebiten or graphics.
  `main.go` only draws.
- The game logic runs headless, so tests can run it.
- Use the engine or a library when it does the job. Do not write it again.
- Add no feature, helper or abstraction that the current step does not need.
- Write code, comments and commit messages in English.

## Process

- One step adds one visible change, at most ~200 hand-written lines, in one commit.
  Lockfiles and generated files do not count.
- A refactor is its own step.
- Each step adds or updates a headless test for its "done when".
- Before each commit, run `go vet ./...` and `go test ./...`. Both must pass.
