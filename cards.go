package main

import (
	_ "embed"
	"encoding/json"
	"math/rand"
)

//go:embed cards.json
var cardsJSON []byte

// UnlockCondition describes a single condition that must be met for a card to
// enter the deck. All conditions on a card must be satisfied simultaneously.
type UnlockCondition struct {
	// Type is one of: "min_turn", "min_lord", "min_dyn_turns",
	//                 "stat_below", "stat_above", "after_card"
	Type string `json:"type"`
	// Value is the numeric threshold (used by all types except "after_card").
	Value int `json:"value"`
	// Stat is the stat name for "stat_below"/"stat_above": gold, knights, peasants, influence.
	Stat string `json:"stat,omitempty"`
	// ID is the card ID required to have been seen (used by "after_card").
	ID string `json:"id,omitempty"`
}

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
	// Unlock / chain fields.
	ID          string            `json:"id,omitempty"`           // unique ID; only set when needed
	UnlockConds []UnlockCondition `json:"unlock_conds,omitempty"` // empty = always available
	NextCardID  string            `json:"next_card_id,omitempty"` // queue this card after either choice
	ChainPart   int               `json:"chain_part,omitempty"`   // 0 = not a chain; 1,2,3... = position
	ChainTotal  int               `json:"chain_total,omitempty"`  // total length of the chain
	ChainOnly   bool              `json:"chain_only,omitempty"`   // never enters normal deck; only via queue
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

// statValue returns the named stat's value from s.
// Recognised names: gold, knights, peasants, influence.
func statValue(s Stats, name string) int {
	switch name {
	case "gold":
		return s.Gold
	case "knights":
		return s.Knights
	case "peasants":
		return s.Peasants
	case "influence":
		return s.Influence
	}
	return 0
}

// isCardAvailable returns true when all of card's unlock conditions are met.
// turnCount is the current lord's turn count (0-based), lordNumber is the
// dynasty's current lord index (1-based), dynastyTurns is the running total
// across all lords, and seenIDs tracks every card ID seen this session.
func isCardAvailable(card Card, turnCount, lordNumber, dynastyTurns int, stats Stats, seenIDs map[string]bool) bool {
	for _, cond := range card.UnlockConds {
		switch cond.Type {
		case "min_turn":
			if turnCount < cond.Value {
				return false
			}
		case "min_lord":
			if lordNumber < cond.Value {
				return false
			}
		case "min_dyn_turns":
			if dynastyTurns < cond.Value {
				return false
			}
		case "stat_below":
			if statValue(stats, cond.Stat) >= cond.Value {
				return false
			}
		case "stat_above":
			if statValue(stats, cond.Stat) <= cond.Value {
				return false
			}
		case "after_card":
			if !seenIDs[cond.ID] {
				return false
			}
		}
	}
	return true
}

// rebuildDeck returns a freshly shuffled deck filtered to cards that are
// currently available. ChainOnly cards are always excluded from the normal deck.
func rebuildDeck(allCards []Card, turnCount, lordNumber, dynastyTurns int, stats Stats, seenIDs map[string]bool) []Card {
	var available []Card
	for _, c := range allCards {
		if !c.ChainOnly && isCardAvailable(c, turnCount, lordNumber, dynastyTurns, stats, seenIDs) {
			available = append(available, c)
		}
	}
	return ShuffleDeck(available)
}
