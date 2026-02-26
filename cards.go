package main

import (
	_ "embed"
	"encoding/json"
	"math/rand"
)

//go:embed cards.json
var cardsJSON []byte

type Card struct {
	Character   string `json:"character"`
	Description string `json:"description"`
	LeftText    string `json:"left_text"`
	RightText   string `json:"right_text"`
	LeftEffect  Stats  `json:"left_effect"`
	RightEffect Stats  `json:"right_effect"`
	// Gamble fields: if true, effect is randomly chosen between Effect and Alt.
	LeftGamble  bool  `json:"left_gamble,omitempty"`
	RightGamble bool  `json:"right_gamble,omitempty"`
	LeftAlt     Stats `json:"left_alt,omitempty"`
	RightAlt    Stats `json:"right_alt,omitempty"`
}

// effectVariance is the ±jitter applied to every non-zero stat change.
const effectVariance = 3

// jitter adds a random offset in [-effectVariance, +effectVariance] to v,
// but only if v is non-zero (stats that shouldn't move stay at zero).
func jitter(v int) int {
	if v == 0 {
		return 0
	}
	return v + rand.Intn(2*effectVariance+1) - effectVariance
}

// resolveEffect picks the correct effect for the chosen side (handling any
// gamble) and applies the variance jitter. Returns the resolved Stats delta
// and whether this was a gamble choice.
func resolveEffect(card Card, side string) (Stats, bool) {
	var effect, alt Stats
	var isGamble bool
	if side == "left" {
		effect, alt, isGamble = card.LeftEffect, card.LeftAlt, card.LeftGamble
	} else {
		effect, alt, isGamble = card.RightEffect, card.RightAlt, card.RightGamble
	}
	if isGamble && rand.Intn(2) == 0 {
		effect = alt
	}
	return Stats{
		Gold:      jitter(effect.Gold),
		Knights:   jitter(effect.Knights),
		Peasants:  jitter(effect.Peasants),
		Influence: jitter(effect.Influence),
	}, isGamble
}

func LoadCards() ([]Card, error) {
	var cards []Card
	if err := json.Unmarshal(cardsJSON, &cards); err != nil {
		return nil, err
	}
	return cards, nil
}

func ShuffleDeck(cards []Card) []Card {
	deck := make([]Card, len(cards))
	copy(deck, cards)
	rand.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	return deck
}

// DrawCard returns the card at index and advances index.
// When the deck is exhausted it reshuffles and resets to 0.
func DrawCard(all []Card, deck *[]Card, index *int) Card {
	if *index >= len(*deck) {
		*deck = ShuffleDeck(all)
		*index = 0
	}
	card := (*deck)[*index]
	*index++
	return card
}
