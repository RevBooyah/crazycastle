package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	cards, err := LoadCards()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load cards: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(newModel(cards), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
