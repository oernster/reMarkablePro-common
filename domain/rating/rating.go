// Package rating is a local rating of players, worked out from the games of one tablet alone.
package rating

import "math"

const (
	// Start is the rating of a player with no rated game.
	Start = 1200
	// Most is what one game can move a rating by.
	Most = 32
	// spread is the difference at which the stronger is expected to score ten times what the weaker does.
	spread  = 400
	tenfold = 10
)

// What a game is worth to a player.
const (
	Loss = 0.0
	Draw = 0.5
	Win  = 1.0
)

// Expected is the score a player is expected to make against another, from 0 to 1.
func Expected(own, other int) float64 {
	return 1 / (1 + math.Pow(tenfold, float64(other-own)/spread))
}

// After are the ratings of two players after a game worth score to the first. What one gains the other loses.
func After(first, second int, score float64) (int, int) {
	change := int(math.Round(Most * (score - Expected(first, second))))
	return first + change, second - change
}
