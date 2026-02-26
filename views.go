package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// cardInnerWidth is the visual width of content inside the card border.
// Total card width = 56: ║ (1) + "  " (2) + content (52) + ║ (1)
const cardInnerWidth = 52

// ── Styles ────────────────────────────────────────────────────────────────────

var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("11"))  // bright yellow
	headerStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("9"))   // bright red
	dynastyStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("14"))  // bright cyan
	subtleStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))              // dark gray
	bonusStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))             // bright green
	deltaGreen   = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	deltaRed     = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	deltaDim     = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
)

// ── Layout helpers ────────────────────────────────────────────────────────────

// centerContent places content in the center of the terminal using lipgloss.
// Falls back to raw content when dimensions are not yet known.
func centerContent(content string, w, h int) string {
	if w == 0 || h == 0 {
		return content
	}
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, content)
}

// ── Word wrap ─────────────────────────────────────────────────────────────────

// wordWrap splits text into lines of at most width characters.
// Uses byte length — safe for the ASCII description text in cards.json.
func wordWrap(text string, width int) []string {
	words := strings.Fields(text)
	var lines []string
	var current strings.Builder
	for _, word := range words {
		if current.Len() == 0 {
			current.WriteString(word)
		} else if current.Len()+1+len(word) <= width {
			current.WriteString(" ")
			current.WriteString(word)
		} else {
			lines = append(lines, current.String())
			current.Reset()
			current.WriteString(word)
		}
	}
	if current.Len() > 0 {
		lines = append(lines, current.String())
	}
	return lines
}

// ── Card box ─────────────────────────────────────────────────────────────────

// cardLine wraps content in a card row, padding to cardInnerWidth.
// Uses lipgloss.Width to correctly handle emoji and ANSI colour codes.
func cardLine(content string) string {
	pad := cardInnerWidth - lipgloss.Width(content)
	if pad < 0 {
		pad = 0
	}
	return "║  " + content + strings.Repeat(" ", pad) + "║"
}

func cardTop() string    { return "╔" + strings.Repeat("═", 54) + "╗" }
func cardBottom() string { return "╚" + strings.Repeat("═", 54) + "╝" }
func cardEmpty() string  { return cardLine("") }

// ── Delta rendering ───────────────────────────────────────────────────────────

func renderDelta(n int) string {
	switch {
	case n > 0:
		return deltaGreen.Render(fmt.Sprintf("+%d", n))
	case n < 0:
		return deltaRed.Render(fmt.Sprintf("%d", n))
	default:
		return deltaDim.Render("--")
	}
}

// ── Card rendering ────────────────────────────────────────────────────────────

func renderCard(card Card) string {
	var lines []string
	lines = append(lines, cardTop())
	lines = append(lines, cardLine(card.Character))
	if card.ChainPart > 0 {
		indicator := fmt.Sprintf("📖 Part %d of %d", card.ChainPart, card.ChainTotal)
		lines = append(lines, cardLine(subtleStyle.Render(indicator)))
	}
	lines = append(lines, cardEmpty())
	for _, wl := range wordWrap(card.Description, 50) {
		lines = append(lines, cardLine(wl))
	}
	lines = append(lines, cardEmpty())

	// Choices row: "← Left text          Right text →"
	// Gamble choices get a 🎲 marker so the player knows they're taking a chance.
	left := "\u2190 " + card.LeftText
	right := card.RightText + " \u2192"
	if card.LeftGamble {
		left = "\u2190 🎲 " + card.LeftText
	}
	if card.RightGamble {
		right = "🎲 " + card.RightText + " \u2192"
	}
	gap := cardInnerWidth - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 2 {
		gap = 2
	}
	lines = append(lines, cardLine(left+strings.Repeat(" ", gap)+right))
	lines = append(lines, cardBottom())
	return strings.Join(lines, "\n")
}

var gambleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("13")) // bright magenta

func renderResult(m model) string {
	r := m.result
	var lines []string
	lines = append(lines, cardTop())
	lines = append(lines, cardLine("You chose: "+m.chosen))
	if m.wasGamble {
		lines = append(lines, cardLine(gambleStyle.Render("🎲 The dice have spoken!")))
	}
	lines = append(lines, cardEmpty())
	lines = append(lines, cardLine("💰 Gold: "+renderDelta(r.Gold)))
	lines = append(lines, cardLine("⚔️  Knights: "+renderDelta(r.Knights)))
	lines = append(lines, cardLine("👥 Peasants: "+renderDelta(r.Peasants)))
	lines = append(lines, cardLine("👑 Influence: "+renderDelta(r.Influence)))
	lines = append(lines, cardEmpty())
	lines = append(lines, cardLine(subtleStyle.Render("Press any key to continue...")))
	lines = append(lines, cardBottom())
	return strings.Join(lines, "\n")
}

// ── Screen renders ────────────────────────────────────────────────────────────

// titleArt is the ASCII logo from the PRD. Backticks are valid in double-quoted
// Go strings; the backslash-heavy line uses a raw literal to avoid escaping.
const titleArt = "   ___                      ___          _   _\n" +
	"  / __| _ _  __ _  ___ _  _/ __| __ _ __| |_| | ___\n" +
	" | (__ | '_|/ _` ||_ / || | (__ / _` (_-<  _| |/ -_)\n" +
	`  \___||_|  \__,_|/__|\_  |\___|\__,_/__/\__|_|\___|` + "\n" +
	"                       |__/"

func renderTitle(m model) string {
	content := titleStyle.Render(titleArt) + "\n\n" +
		"         Press any key to begin...\n" +
		subtleStyle.Render("         (q to quit at any time)")
	return centerContent(content, m.width, m.height)
}

func renderNewDynasty(m model) string {
	name := dynastyStyle.Render("House " + m.dynasty.Name)
	lord := dynastyStyle.Render(
		fmt.Sprintf("Lord %s %s", m.dynasty.Name, RomanNumeral(m.dynasty.LordNumber)),
	)
	content := "A new dynasty rises...\n\n" +
		name + " takes control of the castle.\n" +
		lord + " ascends to the throne.\n\n" +
		subtleStyle.Render("Press any key to begin your reign...")
	return centerContent(content, m.width, m.height)
}

func renderPlaying(m model) string {
	statusBar := subtleStyle.Render(fmt.Sprintf(
		"Turn %-3d  │  House %s, Lord %s  │  ← A   D →  │  Q to quit",
		m.turnCount+1,
		m.dynasty.Name,
		RomanNumeral(m.dynasty.LordNumber),
	))

	var card string
	if m.showResult {
		card = renderResult(m)
	} else {
		card = renderCard(m.current)
	}

	content := m.stats.RenderAll() + "\n\n" + card + "\n\n" + statusBar
	return centerContent(content, m.width, m.height)
}

func deathMessage(stat string, isMax bool) string {
	msgs := map[string][2]string{
		"Gold":      {"Bankruptcy — the castle crumbles", "Greed — you were assassinated by jealous nobles"},
		"Knights":   {"Defenseless — overrun by invaders", "Coup — the knights seized power"},
		"Peasants":  {"Abandoned — everyone fled the kingdom", "Revolt — the mob stormed the castle"},
		"Influence": {"Irrelevant — deposed by your rivals", "Tyrant — overthrown by a coalition"},
	}
	if m, ok := msgs[stat]; ok {
		if isMax {
			return m[1]
		}
		return m[0]
	}
	return "An unknown fate befell the lord"
}

func renderDeath(m model) string {
	var content string
	if m.isCatastrophic {
		header := headerStyle.Render(
			fmt.Sprintf("💀  THE HOUSE OF %s IS NO MORE  💀", strings.ToUpper(m.dynasty.Name)),
		)
		stats := fmt.Sprintf(
			"Lords who ruled: %d\nTotal turns:     %d\nBest reign:      %d turns",
			m.dynasty.LordNumber,
			m.dynasty.TotalTurns+m.turnCount,
			m.dynasty.BestReign,
		)
		content = header + "\n\n" +
			m.deathMsg + "\n\n" +
			stats + "\n\n" +
			"A new house rises from the ashes...\n" +
			subtleStyle.Render("Press any key to start a new dynasty...")
	} else {
		header := headerStyle.Render(fmt.Sprintf(
			"☠️   LORD %s %s HAS FALLEN  ☠️",
			strings.ToUpper(m.dynasty.Name),
			RomanNumeral(m.dynasty.LordNumber),
		))
		heir := dynastyStyle.Render(fmt.Sprintf(
			"Lord %s %s", m.dynasty.Name, RomanNumeral(m.dynasty.LordNumber+1),
		))
		bonus := bonusStyle.Render(m.heirBonusStat + " +5")
		content = header + "\n\n" +
			m.deathMsg + "\n\n" +
			fmt.Sprintf("Reign:         %d turns\n", m.turnCount) +
			fmt.Sprintf("Dynasty total: %d turns\n", m.dynasty.TotalTurns+m.turnCount) +
			"\n" +
			heir + " inherits the castle\n" +
			"with a natural gift for " + bonus + "...\n\n" +
			subtleStyle.Render("Press any key to continue...")
	}
	return centerContent(content, m.width, m.height)
}
