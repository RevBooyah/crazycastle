# CrazyCastle — Product Requirements Document

## Overview

CrazyCastle is a **Reigns-style CLI/TUI card game** built with **Go + Bubble Tea (v1)**. The player is the Lord of a castle, making binary decisions (left/right) on scenario cards. Each decision affects four kingdom stats. If any stat hits 0 or 100, you die. The goal is to survive as many turns as possible while navigating absurd, funny, and dramatic castle scenarios.

**Domain:** CrazyCastle.com
**Theme:** Medieval castle management with a "crazy" comedic tone — absurd jesters, scheming wizards, rowdy peasants, and improbable events.

---

## Core Gameplay Loop

1. **Display** the current scenario card (character + description)
2. **Show** the four stat bars visually
3. **Player chooses** Left (←/A) or Right (→/D)
4. **Apply** stat changes from the chosen side
5. **Check** for death conditions
6. **If alive** → draw next card, go to step 1
7. **If dead** → show death screen, handle inheritance or game over

---

## Stats

Four stats, each ranging from **0 to 100**, starting at **50**:

| Stat | Icon | Description | Death at 0 | Death at 100 |
|------|------|-------------|------------|--------------|
| **Gold** | 💰 | Treasury / economy | Bankruptcy — the castle crumbles | Greed — assassinated by jealous nobles |
| **Knights** | ⚔️ | Military strength | Defenseless — overrun by invaders | Coup — the knights seize power |
| **Peasants** | 👥 | Population / happiness | Abandoned — everyone flees | Revolt — the mob storms the castle |
| **Influence** | 👑 | Political power / reputation | Irrelevant — deposed by rivals | Tyrant — overthrown by coalition |

### Stat Display

Render each stat as a horizontal bar using block characters:

```
💰 Gold      [████████████░░░░░░░░] 58
⚔️  Knights   [██████████░░░░░░░░░░] 50
👥 Peasants  [████████████████░░░░] 82
👑 Influence [██████░░░░░░░░░░░░░░] 30
```

**Color coding:**
- 0–20: Red (danger zone)
- 21–40: Yellow (warning)
- 41–60: Green (safe)
- 61–80: Yellow (warning — getting too high)
- 81–100: Red (danger zone — also deadly!)

Players must keep all stats in the middle. Both extremes are lethal.

---

## Card System

### Card Structure

```go
type Card struct {
    Character   string   // Who is presenting this scenario (with emoji)
    Description string   // The scenario text
    LeftText    string   // Label for left choice
    RightText   string   // Label for right choice
    LeftEffect  Stats    // Stat deltas for left choice
    RightEffect Stats    // Stat deltas for right choice
}
```

### Card Presentation

Cards should NOT show the exact stat changes. The player must judge from context. Only after choosing should they see a brief result message and watch the bars move.

```
╔══════════════════════════════════════════╗
║  🧙 The Royal Treasurer                 ║
║                                          ║
║  "My Lord, the mines are running dry.    ║
║   Shall we tax the peasants more         ║
║   heavily to fill the coffers?"          ║
║                                          ║
║  ← Raise taxes    Leave them be →        ║
╚══════════════════════════════════════════╝
```

### Deck Mechanics

- Start with a **shuffled deck** of all available cards
- Draw from the top one at a time
- When the deck is exhausted, **reshuffle** all cards
- Cards are replayable (this is intentional — different stat states make the same card play differently)

### V1 Starter Deck: ~25 cards

See `cards.json` for the full card data. Cards should cover a mix of all four stats with some wild/random-effect cards for variety.

---

## Inheritance & Death System

### Normal Death (single stat hits 0 or 100)

- Show a dramatic death message based on which stat killed them
- Display reign summary: turns survived, dynasty number
- **Eldest heir inherits:**
  - All stats reset to 50
  - A small bonus: +5 to one random stat (the heir learned from dad's mistakes)
  - Turn counter resets, but **dynasty turn counter** persists
  - Lord number increments (Lord I, Lord II, Lord III...)

### Catastrophic Death (Influence hits 0 AND any other stat is ≤ 15)

- The family name is **ruined**
- Full reset — new dynasty, new family name
- No bonuses carry over
- This is the "real" game over

### Dynasty Tracking

```go
type Dynasty struct {
    Name       string   // Randomly generated family name
    LordNumber int      // Current lord (I, II, III...)
    TotalTurns int      // Across all lords in this dynasty
    BestReign  int      // Longest single lord reign
}
```

**Random family names** (pick from a list): Blackthorn, Ironhold, Stormcliff, Ashvale, Grimwall, Duskmore, Wolfcrest, Thornbury, etc.

---

## Game Screens / States

### 1. Title Screen
```
   ___                      ___          _   _
  / __| _ _  __ _  ___ _  _/ __| __ _ __| |_| | ___
 | (__ | '_|/ _` ||_ / || | (__ / _` (_-<  _| |/ -_)
  \___||_|  \__,_|/__|\_  |\___|\__,_/__/\__|_|\___|
                       |__/

            Press any key to begin...
          (q to quit at any time)
```

### 2. New Dynasty Screen
Shows when starting fresh or after catastrophic death:
```
A new dynasty rises...

House Blackthorn takes control of the castle.
Lord Blackthorn I ascends to the throne.

Press any key to begin your reign...
```

### 3. Gameplay Screen (main loop)
Card display + stat bars + turn counter

### 4. Death Screen
```
☠️  LORD BLACKTHORN III HAS FALLEN  ☠️

Your knights grew too powerful and seized the throne
in a military coup.

Reign: 23 turns
Dynasty total: 67 turns

Lord Blackthorn IV inherits the castle...
Press any key to continue...
```

### 5. Catastrophic Death / Game Over Screen
```
💀 THE HOUSE OF BLACKTHORN IS NO MORE 💀

With no influence and a bankrupt treasury,
the family name has been erased from history.

Final Dynasty Stats:
  Lords who ruled: 4
  Total turns: 67
  Best single reign: 23 turns

A new house rises from the ashes...
Press any key to start a new dynasty...
```

---

## Controls

| Key | Action |
|-----|--------|
| ← or A | Choose left option |
| → or D | Choose right option |
| Q | Quit game |
| Ctrl+C | Force quit |
| Any key | Advance on title/death screens |

---

## Technical Requirements

### Language & Framework
- **Go 1.22+**
- **Bubble Tea v1** (`github.com/charmbracelet/bubbletea`)
- **Lip Gloss** (`github.com/charmbracelet/lipgloss`) for styling
- **Bubbles** (`github.com/charmbracelet/bubbles`) for progress bars if useful

### Build Target
- Single binary, cross-compilable
- Should work in any modern terminal (80+ columns, 24+ rows)
- Graceful fallback if terminal doesn't support Unicode (replace emoji with ASCII)

### Data Storage
- Cards defined in an embedded JSON file (`cards.json`) loaded at startup
- Game state is in-memory only for v1 (no save/load)
- Future: save dynasty high scores to a local JSON file

### Project Structure
See `ARCHITECTURE.md` for full file layout and component design.

---

## Future Enhancements (NOT in v1)

- **Unlockable cards** — certain events only appear after conditions are met
- **Storylines** — multi-card chains that continue across turns
- **Achievements** — "Survived 50 turns", "Lost 3 lords in 10 turns", etc.
- **Save/Load** — persist dynasty progress
- **Card editor** — JSON-based, easy for non-programmers to add cards
- **Multiplayer/leaderboard** — compare dynasty scores
- **Sound effects** — terminal bell or ASCII art animations
- **Web version** — serve the TUI over SSH using Wish (Charm library)
