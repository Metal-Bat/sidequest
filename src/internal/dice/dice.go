// Package dice rolls the guild's twenty-sided die.
package dice

import (
	"fmt"
	"math/rand/v2"
)

const sides = 20

// Roll is the face shown after a throw. Its zero value means nothing was rolled.
type Roll int

// D20 returns a fair roll from 1 to 20.
func D20() Roll {
	return Roll(rand.IntN(sides) + 1)
}

// Message describes the roll, or is empty when nothing was rolled.
func (r Roll) Message() string {
	switch r {
	case 0:
		return ""
	case 1:
		return "A natural 1. The dice are cruel today."
	case sides:
		return "Natural 20! Fortune is with you."
	default:
		return fmt.Sprintf("You rolled %d.", int(r))
	}
}
