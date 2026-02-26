package main

import "math/rand"

var dynastyNames = []string{
	"Blackthorn", "Ironhold", "Stormcliff", "Ashvale", "Grimwall",
	"Duskmore", "Wolfcrest", "Thornbury", "Ravenspire", "Coldwater",
	"Embervale", "Greymoor", "Stonehaven", "Darkwood", "Silvermark",
}

func RandomName() string {
	return dynastyNames[rand.Intn(len(dynastyNames))]
}
