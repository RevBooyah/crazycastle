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
}

func newModel(cards []Card) model {
	return model{
		screen:   titleScreen,
		stats:    NewDefaultStats(),
		dynasty:  NewDynasty(),
		allCards: cards,
		deck:     ShuffleDeck(cards),
	}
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
			m.current = DrawCard(m.allCards, &m.deck, &m.deckIndex)
			m.screen = playingScreen

		case playingScreen:
			if msg.String() == "q" || msg.String() == "Q" {
				return m, tea.Quit
			}
			if m.showResult {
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
					m.current = DrawCard(m.allCards, &m.deck, &m.deckIndex)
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
			if m.isCatastrophic {
				// Full reset — new dynasty
				m.dynasty = NewDynasty()
				m.stats = NewDefaultStats()
				m.turnCount = 0
				m.showResult = false
				m.screen = newDynastyScreen
			} else {
				// Normal death — next lord inherits with a stat bonus
				m.dynasty.NextLord(m.turnCount)
				m.stats = NewDefaultStats()
				ApplyHeirBonus(&m.stats, m.heirBonusStat)
				m.turnCount = 0
				m.showResult = false
				m.current = DrawCard(m.allCards, &m.deck, &m.deckIndex)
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
