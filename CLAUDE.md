# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Summary

CrazyCastle is a Reigns-style TUI card game in Go using Bubble Tea v1. The player makes binary left/right decisions on scenario cards, managing four kingdom stats. Any stat hitting 0 or 100 causes death.

## Commands

```bash
go run .                                        # Run during development
go build -o crazycastle . && ./crazycastle      # Build and run binary
go test ./...                                   # Run all tests
go vet ./...                                    # Lint check

# Cross-compile
GOOS=linux GOARCH=amd64 go build -o crazycastle-linux .
GOOS=darwin GOARCH=arm64 go build -o crazycastle-mac .
GOOS=windows GOARCH=amd64 go build -o crazycastle.exe .
```

## Tech Stack

- **Go 1.22+**, module: `github.com/revbooyah/crazycastle`
- **Bubble Tea v1** (`github.com/charmbracelet/bubbletea`) — NOT v2
- **Lip Gloss v1** (`github.com/charmbracelet/lipgloss`) — styling/colors
- No other external dependencies

## File Structure

```
main.go        Entry point — initializes Bubble Tea program
model.go       Main game model (screen state machine, Update/View)
stats.go       Stats type, bar rendering, death detection
cards.go       Card type, go:embed for cards.json, deck shuffle/draw
dynasty.go     Dynasty/inheritance tracking, Roman numeral formatting
names.go       Random dynasty name generator
views.go       All View() rendering functions per screen state
cards.json     25-card starter deck (embedded — do not load from disk at runtime)
```

## Architecture

### State Machine

Screens are a `screen` enum. Transitions:

```
TitleScreen → (any key) → NewDynastyScreen → (any key) → PlayingScreen
PlayingScreen → (stat hits 0 or 100) → DeathScreen
DeathScreen → (any key) → PlayingScreen (normal death) or NewDynastyScreen (catastrophic)
NewDynastyScreen ← catastrophic death loops back here
```

### Core Types

**`model` struct** (model.go): holds `screen`, `Stats`, `Dynasty`, `deck []Card`, `deckIndex`, `current Card`, `turnCount`, `chosen string`, `result Stats`, `showResult bool`, `deathMsg string`, `isCatastrophic bool`, `width/height int`.

**`Stats`** (stats.go): `Gold`, `Knights`, `Peasants`, `Influence` (all int, 0–100, start at 50). Key methods: `Apply(delta Stats)` clamps to 0–100; `CheckDeath() (bool, string, bool)` returns whether dead, which stat, and whether it hit max; `IsCatastrophic()` — true when Influence==0 AND any other stat ≤ 15; `RenderBar()` / `RenderAll()`.

**`Card`** (cards.go): `Character`, `Description`, `LeftText`, `RightText`, `LeftEffect Stats`, `RightEffect Stats`. Use `//go:embed cards.json` and `var cardsJSON []byte`. When deck exhausted, reshuffle all cards.

**`Dynasty`** (dynasty.go): `Name string`, `LordNumber int`, `TotalTurns int`, `BestReign int`. Normal death → `NextLord()`, stats reset to 50 + random +5 bonus. Catastrophic death → full reset, new dynasty name.

### Rendering Specs

- **Stat bars**: 20 chars wide using `█` (filled) / `░` (empty). Color by value: 0–20 red, 21–40 yellow, 41–60 green, 61–80 yellow, 81–100 red.
- **Card box**: 44 chars wide with `╔═╗║╚╝` box-drawing chars. Inner text width ~38 chars — implement `wordWrap(text string, width int) []string` without external libraries.
- **Stat deltas after choice**: show `+N` (green), `-N` (red), `--` (no change). Player sees deltas briefly before next card.
- **Stats are visible as bars at all times** — but delta values are HIDDEN during card selection.

### Controls

- `←` / `A` — choose left; `→` / `D` — choose right
- `Q` / `Ctrl+C` — quit
- Any key — advance on title/death/dynasty screens

## Build Order

Build in phases, testing each before proceeding:

1. **Skeleton** — `main.go` with "Hello CrazyCastle", quit on Q
2. **Stats & Rendering** — `stats.go` with bar rendering and death detection
3. **Cards** — `cards.go` with embed, parsing, shuffle, draw
4. **Game Loop** — full model with screens, left/right input, result display
5. **Dynasty & Inheritance** — `dynasty.go`, `names.go`, death → inheritance logic
6. **Polish** — title screen ASCII art, death screen flavor text, word wrap, terminal centering, resize handling

## Constraints

- No Bubble Tea v2
- No save/load (future feature)
- No networking
- No dependencies beyond bubbletea and lipgloss
- Binary must be self-contained (use `go:embed` for cards.json)
- No exact stat numbers shown during card selection — bars only
