# CrazyCastle — Technical Architecture

## Project Structure

```
crazycastle/
├── main.go              # Entry point, initializes Bubble Tea program
├── model.go             # Main game model (state machine)
├── cards.go             # Card type definitions and deck logic
├── stats.go             # Stats type, rendering, death detection
├── dynasty.go           # Dynasty/inheritance tracking
├── views.go             # All View() rendering functions
├── names.go             # Random dynasty name generator
├── cards.json           # Card data (embedded via go:embed)
├── go.mod
├── go.sum
├── README.md
├── PRD.md
└── ARCHITECTURE.md
```

---

## Dependencies

```
github.com/charmbracelet/bubbletea  v1.x   (TUI framework)
github.com/charmbracelet/lipgloss   v1.x   (terminal styling)
```

Use `go:embed` for `cards.json` — no external file dependencies at runtime.

---

## Game State Machine

The game has these states/screens, managed by a `screen` enum in the model:

```
┌─────────────┐
│  TitleScreen │
└──────┬──────┘
       │ any key
       ▼
┌──────────────┐
│ NewDynasty   │ ◄─── catastrophic death loops back here
└──────┬───────┘
       │ any key
       ▼
┌──────────────┐
│  Playing     │ ◄─── normal death loops back here (new lord)
│  (main loop) │
└──────┬───────┘
       │ stat hits 0 or 100
       ▼
┌──────────────────┐
│ DeathScreen      │
│ (normal or       │
│  catastrophic)   │
└──────┬───────────┘
       │ any key
       ▼
  [NewDynasty] or [Playing] depending on death type
```

---

## Core Data Types

### model (main.go / model.go)

```go
type model struct {
    screen    screen        // Current screen state
    stats     Stats         // Current lord's stats
    dynasty   Dynasty       // Dynasty tracking
    deck      []Card        // Shuffled card deck
    deckIndex int           // Current position in deck
    current   Card          // Currently displayed card
    turnCount int           // Current lord's turn count
    chosen    string        // "left" or "right" after choosing (for result display)
    result    Stats         // The stat delta that was applied
    showResult bool         // Whether we're showing the result of a choice
    deathMsg  string        // Death flavor text
    isCatastrophic bool     // Whether current death is catastrophic
    width     int           // Terminal width
    height    int           // Terminal height
}

type screen int
const (
    titleScreen screen = iota
    newDynastyScreen
    playingScreen
    deathScreen
)
```

### Stats (stats.go)

```go
type Stats struct {
    Gold      int `json:"gold"`
    Knights   int `json:"knights"`
    Peasants  int `json:"peasants"`
    Influence int `json:"influence"`
}

// NewDefaultStats returns starting stats (all 50)
func NewDefaultStats() Stats

// Apply adds a delta to current stats, clamping to 0-100
func (s *Stats) Apply(delta Stats)

// CheckDeath returns (isDead bool, stat string, isMax bool)
// stat is which stat caused death, isMax is whether it hit 100 (vs 0)
func (s Stats) CheckDeath() (bool, string, bool)

// IsCatastrophic checks if this is a catastrophic death
// (Influence at 0 AND any other stat <= 15)
func (s Stats) IsCatastrophic() bool

// RenderBar renders a single stat as a colored bar
func (s Stats) RenderBar(name string, icon string, value int) string

// RenderAll renders all four stat bars
func (s Stats) RenderAll() string
```

### Card (cards.go)

```go
type Card struct {
    Character   string `json:"character"`
    Description string `json:"description"`
    LeftText    string `json:"left_text"`
    RightText   string `json:"right_text"`
    LeftEffect  Stats  `json:"left_effect"`
    RightEffect Stats  `json:"right_effect"`
}

//go:embed cards.json
var cardsJSON []byte

func LoadCards() ([]Card, error)
func ShuffleDeck(cards []Card) []Card
func DrawCard(deck []Card, index *int) Card
```

### Dynasty (dynasty.go)

```go
type Dynasty struct {
    Name       string
    LordNumber int   // I, II, III...
    TotalTurns int
    BestReign  int
}

func NewDynasty() Dynasty       // Generate random name, start at Lord I
func (d *Dynasty) NextLord()    // Increment lord number
func (d *Dynasty) RecordReign(turns int)  // Update total and best
func RomanNumeral(n int) string // Convert int to Roman numeral
```

---

## Bubble Tea Integration

### Init()

```go
func (m model) Init() tea.Cmd {
    return nil  // No initial commands needed
}
```

### Update()

Handle key presses based on current screen:

**TitleScreen:** Any key → transition to NewDynastyScreen
**NewDynastyScreen:** Any key → transition to PlayingScreen, draw first card
**PlayingScreen:**
  - If `showResult` is true: any key → check death or draw next card
  - If `showResult` is false:
    - Left/A → apply left effect, set showResult
    - Right/D → apply right effect, set showResult
  - Q → quit

**DeathScreen:** Any key → NewDynastyScreen (catastrophic) or PlayingScreen (normal, next lord)

Also handle `tea.WindowSizeMsg` to track terminal dimensions.

### View()

Switch on `m.screen` and call the appropriate render function from `views.go`.

---

## Rendering Details

### Stat Bars

Use Lip Gloss for coloring. Each bar is 20 characters wide.

```
💰 Gold      [████████████░░░░░░░░] 58
```

Color logic (based on value 0-100):
- 0-20:  Red foreground
- 21-40: Yellow foreground
- 41-60: Green foreground
- 61-80: Yellow foreground
- 81-100: Red foreground

Use `█` for filled, `░` for empty.

### Card Box

Use box-drawing characters for the card frame:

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

Card width: 44 characters (fixed). Word-wrap the description text to fit.

### Result Display

After choosing, briefly show:

```
╔══════════════════════════════════════════╗
║  You chose: Raise taxes                  ║
║                                          ║
║  💰 Gold +15  ⚔️ Knights --              ║
║  👥 Peasants -10  👑 Influence -5        ║
║                                          ║
║  Press any key to continue...            ║
╚══════════════════════════════════════════╝
```

Show deltas with `+N` (green), `-N` (red), `--` (no change).

---

## Word Wrapping

The card description text needs to be word-wrapped to fit within the card box (roughly 38 chars inner width). Implement a simple `wordWrap(text string, width int) []string` utility. Do NOT use an external library for this.

---

## Build & Run

```bash
# Development
go run .

# Build single binary
go build -o crazycastle .

# Cross-compile
GOOS=linux GOARCH=amd64 go build -o crazycastle-linux .
GOOS=darwin GOARCH=arm64 go build -o crazycastle-mac .
GOOS=windows GOARCH=amd64 go build -o crazycastle.exe .
```

---

## Testing Notes

- Test stat clamping: ensure Apply() never goes below 0 or above 100
- Test death detection: verify all 8 death conditions (4 stats × 2 extremes)
- Test catastrophic death: Influence 0 + another stat ≤ 15
- Test deck reshuffling: when all cards drawn, deck reshuffles
- Test Roman numerals: 1→I, 4→IV, 9→IX, 14→XIV, etc.
