# 🏰 CrazyCastle

A Reigns-style terminal card game built with Go and Bubble Tea.

You are the Lord of a crazy castle. Cards appear. You choose left or right. Your kingdom thrives or collapses. You die. Your heir tries again.

![Platform](https://img.shields.io/badge/platform-terminal-black)
![Language](https://img.shields.io/badge/language-Go-00ADD8)

## Quick Start

```bash
git clone https://github.com/revbooyah/crazycastle
cd crazycastle
go run .
```

Or build a single binary:

```bash
go build -o crazycastle .
./crazycastle
```

Requires Go 1.22+. No other dependencies needed at runtime — the binary is fully self-contained.

## How to Play

A character appears with a scenario and two choices. Pick one.

| Key | Action |
|-----|--------|
| `←` or `A` | Choose the left option |
| `→` or `D` | Choose the right option |
| `Q` | Quit |
| Any key | Advance on title / result / death screens |

Keep all four kingdom stats out of the danger zones. Both extremes are lethal — a stat at 0 or 100 ends your reign.

## Stats

Each stat runs from 0 to 100. Start at 50. Stay near the middle.

| Stat | Death at 0 | Death at 100 |
|------|------------|--------------|
| 💰 **Gold** | Bankruptcy — the castle crumbles | Greed — assassinated by jealous nobles |
| ⚔️ **Knights** | Defenseless — overrun by invaders | Coup — the knights seize power |
| 👥 **Peasants** | Abandoned — everyone flees | Revolt — the mob storms the castle |
| 👑 **Influence** | Irrelevant — deposed by rivals | Tyrant — overthrown by coalition |

The bars are colour-coded: green is safe, yellow is a warning, red is danger.

## Dynasty System

When you die, your eldest heir inherits the castle with all stats reset to 50, plus a small bonus (+5) to one random stat they inherited from their predecessor. Your dynasty's total turns and best reign carry forward.

If your Influence hits 0 and another stat is also critical (≤ 15), it's a **catastrophic death** — the family name is erased and a new dynasty must start from scratch.

## Gamble Cards

Some cards are marked with 🎲 on a choice. These are gambles — the outcome is random (50/50 between a good result and a bad one). The card description will always make it clear you're taking a chance. The result is revealed after you choose.

## Card Variance

Every card effect has a small random component (±3). A card that would normally give you +15 Gold might give you +12 or +18 instead. This keeps the game unpredictable even when you've seen the cards before.

## Building for Distribution

```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o crazycastle-linux .

# macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o crazycastle-mac .

# macOS (Intel)
GOOS=darwin GOARCH=amd64 go build -o crazycastle-mac-intel .

# Windows
GOOS=windows GOARCH=amd64 go build -o crazycastle.exe .
```

The output is a single binary with no runtime dependencies.

## Adding Cards

Edit `cards.json`. Each card needs:

```json
{
  "character": "🧙 The Royal Treasurer",
  "description": "The scenario text shown on the card.",
  "left_text": "Left choice label",
  "right_text": "Right choice label",
  "left_effect":  { "gold": 15, "knights": 0, "peasants": -10, "influence": -5 },
  "right_effect": { "gold": -5, "knights": 0, "peasants": 5, "influence": 0 }
}
```

**Guidelines:**
- Effects typically range from -25 to +25. Larger swings make for more dramatic (and dangerous) cards.
- Keep choice labels short — left + right combined should be under 48 characters.
- Neither choice should be obviously correct. Both should cost something.
- The "crazy" tone is intentional. Lean into it.

### Gamble Cards

Add `"left_gamble": true` (or `"right_gamble"`) and a `"left_alt"` effect to create a 50/50 gamble. The card description should hint that the outcome is uncertain.

```json
{
  "character": "🎲 Lord Pemberton the Gambler",
  "description": "He slaps three chests of gold on the table. Double or nothing.",
  "left_text": "Accept the wager",
  "right_text": "Decline gracefully",
  "left_gamble": true,
  "left_effect":  { "gold": 30, "knights": 0, "peasants": 0, "influence": 10 },
  "left_alt":     { "gold": -25, "knights": 0, "peasants": 0, "influence": -10 },
  "right_effect": { "gold": 0, "knights": 0, "peasants": 0, "influence": -5 }
}
```

## Project Structure

| File | Purpose |
|------|---------|
| `main.go` | Entry point |
| `model.go` | Game state machine (Bubble Tea model) |
| `cards.go` | Card type, deck logic, effect resolution |
| `stats.go` | Stat type, bar rendering, death detection |
| `dynasty.go` | Dynasty tracking, Roman numerals |
| `names.go` | Random dynasty name list |
| `views.go` | All screen rendering |
| `cards.json` | Card data (embedded in binary at build time) |

See [ARCHITECTURE.md](ARCHITECTURE.md) for full technical details and [PRD.md](PRD.md) for game design notes.

## License

MIT
