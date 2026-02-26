package main

import tea "github.com/charmbracelet/bubbletea"

type screen int

const (
	titleScreen screen = iota
	newDynastyScreen
	playingScreen
	deathScreen
)

type model struct {
	screen         screen
	stats          Stats
	dynasty        Dynasty
	allCards       []Card
	deck           []Card
	deckIndex      int
	current        Card
	turnCount      int
	chosen         string // display text of the chosen option
	result         Stats  // stat delta that was applied
	wasGamble      bool   // whether the last choice was a gamble card
	showResult     bool
	deathMsg       string
	isCatastrophic bool
	heirBonusStat  string // which stat the heir gets +5 on normal death
	width          int
	height         int
	// Unlock / chain state.
	seenCardIDs map[string]bool // IDs of cards seen this session; never reset
	cardQueue   []Card          // chain cards waiting to be drawn next
	cardIndex   map[string]Card // ID → Card lookup built at init
}

func newModel(cards []Card) model {
	seenIDs := make(map[string]bool)
	index := make(map[string]Card)
	for _, c := range cards {
		if c.ID != "" {
			index[c.ID] = c
		}
	}
	dynasty := NewDynasty()
	stats := NewDefaultStats()
	deck := rebuildDeck(cards, 0, dynasty.LordNumber, dynasty.TotalTurns, stats, seenIDs)
	return model{
		screen:      titleScreen,
		stats:       stats,
		dynasty:     dynasty,
		allCards:    cards,
		deck:        deck,
		seenCardIDs: seenIDs,
		cardIndex:   index,
	}
}

// drawNext pops the front of cardQueue if non-empty, otherwise draws from the
// deck (rebuilding it when exhausted).
func (m *model) drawNext() Card {
	if len(m.cardQueue) > 0 {
		card := m.cardQueue[0]
		m.cardQueue = m.cardQueue[1:]
		return card
	}
	if m.deckIndex >= len(m.deck) {
		m.deck = rebuildDeck(m.allCards, m.turnCount, m.dynasty.LordNumber, m.dynasty.TotalTurns, m.stats, m.seenCardIDs)
		m.deckIndex = 0
	}
	card := m.deck[m.deckIndex]
	m.deckIndex++
	return card
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}

		switch m.screen {
		case titleScreen:
			if msg.String() == "q" || msg.String() == "Q" {
				return m, tea.Quit
			}
			m.screen = newDynastyScreen

		case newDynastyScreen:
			if msg.String() == "q" || msg.String() == "Q" {
				return m, tea.Quit
			}
			m.current = m.drawNext()
			m.screen = playingScreen

		case playingScreen:
			if msg.String() == "q" || msg.String() == "Q" {
				return m, tea.Quit
			}
			if m.showResult {
				// Record the card as seen and queue any chain follow-up.
				if m.current.ID != "" {
					m.seenCardIDs[m.current.ID] = true
				}
				if m.current.NextCardID != "" {
					if next, ok := m.cardIndex[m.current.NextCardID]; ok {
						m.cardQueue = append(m.cardQueue, next)
					}
				}
				// Any key after result: check death or advance
				dead, stat, isMax := m.stats.CheckDeath()
				if dead {
					m.deathMsg = deathMessage(stat, isMax)
					m.isCatastrophic = m.stats.IsCatastrophic()
					if !m.isCatastrophic {
						m.heirBonusStat = RandomBonusStat()
					}
					m.screen = deathScreen
				} else {
					m.showResult = false
					m.turnCount++
					m.current = m.drawNext()
				}
			} else {
				switch msg.String() {
				case "left", "a", "A":
					m.result, m.wasGamble = resolveEffect(m.current, "left")
					m.chosen = m.current.LeftText
					m.stats.Apply(m.result)
					m.showResult = true
				case "right", "d", "D":
					m.result, m.wasGamble = resolveEffect(m.current, "right")
					m.chosen = m.current.RightText
					m.stats.Apply(m.result)
					m.showResult = true
				}
			}

		case deathScreen:
			if msg.String() == "q" || msg.String() == "Q" {
				return m, tea.Quit
			}
			// Clear any queued chain cards — the new lord starts fresh.
			m.cardQueue = nil
			if m.isCatastrophic {
				// Full reset — new dynasty (seenCardIDs persists for the session)
				m.dynasty = NewDynasty()
				m.stats = NewDefaultStats()
				m.turnCount = 0
				m.showResult = false
				m.deck = rebuildDeck(m.allCards, 0, m.dynasty.LordNumber, m.dynasty.TotalTurns, m.stats, m.seenCardIDs)
				m.deckIndex = 0
				m.screen = newDynastyScreen
			} else {
				// Normal death — next lord inherits with a stat bonus
				m.dynasty.NextLord(m.turnCount)
				m.stats = NewDefaultStats()
				ApplyHeirBonus(&m.stats, m.heirBonusStat)
				m.turnCount = 0
				m.showResult = false
				m.deck = rebuildDeck(m.allCards, 0, m.dynasty.LordNumber, m.dynasty.TotalTurns, m.stats, m.seenCardIDs)
				m.deckIndex = 0
				m.current = m.drawNext()
				m.screen = playingScreen
			}
		}
	}
	return m, nil
}

func (m model) View() string {
	switch m.screen {
	case titleScreen:
		return renderTitle(m)
	case newDynastyScreen:
		return renderNewDynasty(m)
	case playingScreen:
		return renderPlaying(m)
	case deathScreen:
		return renderDeath(m)
	}
	return ""
}
