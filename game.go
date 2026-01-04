package main

import (
	"fmt"
	"math/rand"
)

func playGame(p1, p2 *Player, silent bool) GameState {
	b := NewBoard()
	turn := p1.Symbol

	for {
		var r, c int
		if turn == p1.Symbol {
			r, c = p1.Act(b)
		} else {
			r, c = p2.Act(b)
		}

		if r == -1 {
			return Draw
		}

		b.UpdateState(r, c, CellState(turn))

		status := b.CheckWinner()
		if status != Ongoing {
			if !silent {
				b.Print()
				switch status {
				case XWins:
					fmt.Println("Player X Wins!")
				case OWins:
					fmt.Println("Player O Wins!")
				case Draw:
					fmt.Println("Draw!")
				}
			}
			return status
		}

		if turn == p1.Symbol {
			turn = p2.Symbol
		} else {
			turn = p1.Symbol
		}
	}
}

func trainAgents(p1, p2 *Player, numGames int) {
	agentAWins := 0
	agentBWins := 0
	draws := 0

	for game := 1; game <= numGames; game++ {
		epsilon := 0.1 * (1.0 - float64(game)/float64(numGames))
		if epsilon < 0.01 {
			epsilon = 0.01
		}
		p1.Epsilon = epsilon
		p2.Epsilon = epsilon

		var firstAgent, secondAgent *Player
		var isAgentAFirst bool
		if rand.Intn(2) == 0 {
			firstAgent = p1
			secondAgent = p2
			isAgentAFirst = true
		} else {
			firstAgent = p2
			secondAgent = p1
			isAgentAFirst = false
		}

		firstAgent.Symbol = int64(PlayerX)
		secondAgent.Symbol = int64(PlayerO)

		result := playGame(firstAgent, secondAgent, true)

		var rewardX, rewardO float64
		switch result {
		case XWins:
			rewardX = 1.0
			rewardO = 0.0
			if isAgentAFirst {
				agentAWins++
			} else {
				agentBWins++
			}
		case OWins:
			rewardX = 0.0
			rewardO = 1.0
			if isAgentAFirst {
				agentBWins++
			} else {
				agentAWins++
			}
		case Draw:
			rewardX = 0.5
			rewardO = 0.5
			draws++
		default:
			rewardX = 0.5
			rewardO = 0.5
		}

		if firstAgent.Symbol == int64(PlayerX) {
			firstAgent.UpdateValueTable(rewardX)
			secondAgent.UpdateValueTable(rewardO)
		} else {
			firstAgent.UpdateValueTable(rewardO)
			secondAgent.UpdateValueTable(rewardX)
		}

		if game%1000 == 0 {
			fmt.Print(RenderClear(1))
			fmt.Printf("Game %d | AgentA Wins: %d (%.2f%%) | AgentB Wins: %d (%.2f%%) | Draws: %d (%.2f%%) | Epsilon: %.4f\n",
				game,
				agentAWins, float64(agentAWins)*100/float64(game),
				agentBWins, float64(agentBWins)*100/float64(game),
				draws, float64(draws)*100/float64(game),
				epsilon)
		}
	}

	fmt.Print(RenderStats(agentAWins, agentBWins, draws, numGames, 0.0))

	p1.Epsilon = 0.0
	p2.Epsilon = 0.0
}
