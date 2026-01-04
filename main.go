package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	agentA := NewPlayer(int64(PlayerX), 0.1, 0.03)
	agentB := NewPlayer(int64(PlayerO), 0.1, 0.03)

	agentA.loadPolicy()
	agentB.loadPolicy()

	trainAgents(agentA, agentB, 1_000_000)

	defer agentA.persistValueTable()
	defer agentB.persistValueTable()

	fmt.Print(RenderClear(2))
	fmt.Println("╔═══════════════════════════════════╗")
	fmt.Println("║  Interactive Play vs Trained Bot  ║")
	fmt.Println("╚═══════════════════════════════════╝")
	fmt.Println("")

	interactiveGames := 0

	for {
		b := NewBoard()
		interactiveGames++

		humanPlaysX := rand.Intn(2) == 0
		var humanSymbol, agentSymbol CellState

		if humanPlaysX {
			humanSymbol = PlayerX
			agentSymbol = PlayerO
			fmt.Println(RenderPrompt("X", true))
		} else {
			humanSymbol = PlayerO
			agentSymbol = PlayerX
			fmt.Println(RenderPrompt("O", true))
			fmt.Println(RenderPrompt("O", true))
		}

		var agent *Player
		if rand.Intn(2) == 0 {
			agent = agentA
		} else {
			agent = agentB
		}

		turn := PlayerX

		for {
			if turn == humanSymbol {
				fmt.Print("Enter cell (0-8) or 'quit': ")
				if !scanner.Scan() {
					return
				}
				text := scanner.Text()
				if text == "quit" {
					return
				}
				cell, err := strconv.Atoi(text)
				if err != nil || cell < 0 || cell > 8 {
					fmt.Println("Invalid input. Use: 0-8")
					continue
				}
				r, c := cell/3, cell%3
				if b.states[r][c] != EmptyCell {
					fmt.Println("Cell already occupied!")
					continue
				}
				b.UpdateState(r, c, humanSymbol)
				turn = agentSymbol
			} else {
				r, c := agent.Act(b)
				if r == -1 {
					break
				}
				agentSymbolStr := map[CellState]string{PlayerX: "X", PlayerO: "O"}[agentSymbol]
				b.UpdateState(r, c, agentSymbol)
				fmt.Println(RenderAgentMove(r, c, agentSymbolStr))
				turn = humanSymbol
			}
			fmt.Println(RenderBoard(b))

			status := b.CheckWinner()
			if status != Ongoing {
				fmt.Println(RenderGameResult(status))
				var reward float64

				switch status {
				case XWins:
					if agentSymbol == PlayerX {
						reward = 1.0
					} else {
						reward = 0.0
					}
				case OWins:
					if agentSymbol == PlayerO {
						reward = 1.0
					} else {
						reward = 0.0
					}
				default:
					reward = 0.5
				}

				agent.UpdateValueTable(reward)
				break
			}
		}
		fmt.Println("")
	}
}
