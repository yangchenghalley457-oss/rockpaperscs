package rps

import (
	"math/rand"
)

const (
	ROCK         = 0
	PAPER        = 1
	SCISSORS     = 2
	PLAYERWINS   = 1
	COMPUTERWINS = 2
	DRAW         = 3
)

func PlayRound(playerValue int) (int, string, string) {
	computerValue := rand.Intn(3)
	computerChoice := ""
	roundResult := ""
	winner := 0

	switch computerValue {
	case ROCK:
		computerChoice = "Computer choose ROCK"
	case PAPER:
		computerChoice = "computer choose PAPER"
	case SCISSORS:
		computerChoice = "computer choose SCISSORS"
	default:
		return winner, "Invalid Computer choice", "Invalid round"
	}

	if playerValue == computerValue {
		roundResult = "It's a darw"
		winner = DRAW
	} else if playerValue == (computerValue+1)%3 {
		roundResult = "Player Wins!"
		winner = PLAYERWINS
	} else {
		roundResult = "computer wins!"
		winner = COMPUTERWINS
	}
	return winner, computerChoice, roundResult
}
