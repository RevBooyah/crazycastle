package main

import "math/rand"

// bonusStats maps stat names to their apply functions for the heir bonus.
var bonusStatNames = []string{"Gold", "Knights", "Peasants", "Influence"}

// RandomBonusStat picks a random stat name for the heir's +5 inheritance bonus.
func RandomBonusStat() string {
	return bonusStatNames[rand.Intn(len(bonusStatNames))]
}

// ApplyHeirBonus adds +5 to the named stat, clamped to 100.
func ApplyHeirBonus(s *Stats, stat string) {
	switch stat {
	case "Gold":
		s.Gold = clamp(s.Gold+5, 0, 100)
	case "Knights":
		s.Knights = clamp(s.Knights+5, 0, 100)
	case "Peasants":
		s.Peasants = clamp(s.Peasants+5, 0, 100)
	case "Influence":
		s.Influence = clamp(s.Influence+5, 0, 100)
	}
}

type Dynasty struct {
	Name       string
	LordNumber int
	TotalTurns int
	BestReign  int
}

func NewDynasty() Dynasty {
	return Dynasty{
		Name:       RandomName(),
		LordNumber: 1,
	}
}

// NextLord records the reign stats and advances to the next lord.
func (d *Dynasty) NextLord(reignTurns int) {
	d.TotalTurns += reignTurns
	if reignTurns > d.BestReign {
		d.BestReign = reignTurns
	}
	d.LordNumber++
}

// RomanNumeral converts a positive integer to a Roman numeral string.
func RomanNumeral(n int) string {
	type pair struct {
		val int
		sym string
	}
	pairs := []pair{
		{1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"},
		{100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"},
		{10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"},
	}
	result := ""
	for _, p := range pairs {
		for n >= p.val {
			result += p.sym
			n -= p.val
		}
	}
	return result
}
