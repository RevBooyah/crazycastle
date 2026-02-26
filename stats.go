package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

type Stats struct {
	Gold      int `json:"gold"`
	Knights   int `json:"knights"`
	Peasants  int `json:"peasants"`
	Influence int `json:"influence"`
}

func NewDefaultStats() Stats {
	return Stats{Gold: 50, Knights: 50, Peasants: 50, Influence: 50}
}

func clamp(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func (s *Stats) Apply(delta Stats) {
	s.Gold = clamp(s.Gold+delta.Gold, 0, 100)
	s.Knights = clamp(s.Knights+delta.Knights, 0, 100)
	s.Peasants = clamp(s.Peasants+delta.Peasants, 0, 100)
	s.Influence = clamp(s.Influence+delta.Influence, 0, 100)
}

// CheckDeath returns (isDead, whichStat, hitMax).
// hitMax is true if the stat reached 100, false if it reached 0.
func (s Stats) CheckDeath() (bool, string, bool) {
	check := func(name string, v int) (bool, string, bool) {
		if v <= 0 {
			return true, name, false
		}
		if v >= 100 {
			return true, name, true
		}
		return false, "", false
	}
	if dead, stat, max := check("Gold", s.Gold); dead {
		return dead, stat, max
	}
	if dead, stat, max := check("Knights", s.Knights); dead {
		return dead, stat, max
	}
	if dead, stat, max := check("Peasants", s.Peasants); dead {
		return dead, stat, max
	}
	if dead, stat, max := check("Influence", s.Influence); dead {
		return dead, stat, max
	}
	return false, "", false
}

// IsCatastrophic returns true when Influence is 0 and any other stat is ≤ 15.
func (s Stats) IsCatastrophic() bool {
	if s.Influence > 0 {
		return false
	}
	return s.Gold <= 15 || s.Knights <= 15 || s.Peasants <= 15
}

var (
	colorRed    = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	colorYellow = lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	colorGreen  = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
)

func barColor(value int) lipgloss.Style {
	switch {
	case value <= 20 || value >= 81:
		return colorRed
	case value <= 40 || value >= 61:
		return colorYellow
	default:
		return colorGreen
	}
}

// RenderBar renders a single stat as a colored 20-char bar.
// e.g. "💰 Gold      [████████████░░░░░░░░]"
func RenderBar(label, icon string, value int) string {
	const barWidth = 20
	filled := barWidth * value / 100
	if filled > barWidth {
		filled = barWidth
	}
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
	style := barColor(value)
	return fmt.Sprintf("%s %-10s [%s]", icon, label, style.Render(bar))
}

// RenderAll renders all four stat bars.
func (s Stats) RenderAll() string {
	lines := []string{
		RenderBar("Gold", "💰", s.Gold),
		RenderBar("Knights", "⚔️", s.Knights),
		RenderBar("Peasants", "👥", s.Peasants),
		RenderBar("Influence", "👑", s.Influence),
	}
	return strings.Join(lines, "\n")
}
