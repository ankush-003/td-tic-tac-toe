package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	// Colors
	colorX      = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)              // Red
	colorO      = lipgloss.NewStyle().Foreground(lipgloss.Color("33")).Bold(true)               // Blue
	colorEmpty  = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))                         // Gray
	colorBorder = lipgloss.NewStyle().Foreground(lipgloss.Color("242"))                         // Dark gray
	colorTitle  = lipgloss.NewStyle().Foreground(lipgloss.Color("226")).Bold(true).Italic(true) // Yellow
	colorWin    = lipgloss.NewStyle().Foreground(lipgloss.Color("46")).Bold(true)               // Green
	colorLose   = lipgloss.NewStyle().Foreground(lipgloss.Color("196")).Bold(true)              // Red
	colorDraw   = lipgloss.NewStyle().Foreground(lipgloss.Color("226")).Bold(true)              // Yellow

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("238")).
			Padding(1, 2)

	cellWidth = 3
)

// RenderBoard renders the tic-tac-toe board with colors and position numbers
func RenderBoard(b *Board) string {
	lines := []string{}
	lines = append(lines, colorTitle.Render("╔═══════════════╗"))
	lines = append(lines, colorTitle.Render("║  TIC TAC TOE  ║"))
	lines = append(lines, colorTitle.Render("╚═══════════════╝"))
	lines = append(lines, "")
	lines = append(lines, colorBorder.Render("┌───┬───┬───┐"))

	for i := 0; i < 3; i++ {
		row := colorBorder.Render("│")
		for j := 0; j < 3; j++ {
			cell := b.states[i][j]
			var symbol string
			switch cell {
			case PlayerX:
				symbol = colorX.Render(" X ")
			case PlayerO:
				symbol = colorO.Render(" O ")
			default:
				// Show position number for empty cells
				pos := i*3 + j
				symbol = colorEmpty.Render(fmt.Sprintf(" %d ", pos))
			}
			row += symbol + colorBorder.Render("│")
		}
		lines = append(lines, row)

		// Add middle separator or bottom border
		if i < 2 {
			lines = append(lines, colorBorder.Render("├───┼───┼───┤"))
		} else {
			lines = append(lines, colorBorder.Render("└───┴───┴───┘"))
		}
	}
	lines = append(lines, "")

	return strings.Join(lines, "\n")
}

// RenderStats renders training stats
func RenderStats(wins, losses, draws, totalGames int, epsilon float64) string {
	winPct := float64(wins) * 100 / float64(totalGames)
	lossPct := float64(losses) * 100 / float64(totalGames)
	drawPct := float64(draws) * 100 / float64(totalGames)

	stats := fmt.Sprintf(`
Wins:     %s (%5.2f%%)
Losses:   %s (%5.2f%%)
Draws:    %s (%5.2f%%)
Epsilon:  %.4f
`, colorWin.Render(fmt.Sprintf("%6d", wins)), winPct,
		colorLose.Render(fmt.Sprintf("%6d", losses)), lossPct,
		colorDraw.Render(fmt.Sprintf("%6d", draws)), drawPct,
		epsilon)

	return boxStyle.Render(stats)
}

// RenderGameResult renders the final game result
func RenderGameResult(result GameState) string {
	var msg string
	var style lipgloss.Style

	switch result {
	case XWins:
		msg = "✓ X WINS!"
		style = colorWin
	case OWins:
		msg = "✓ O WINS!"
		style = colorWin
	case Draw:
		msg = "= DRAW"
		style = colorDraw
	default:
		msg = "Game Ongoing"
		style = colorEmpty
	}

	return boxStyle.Render(style.Render(msg))
}

// RenderPrompt renders an input prompt with styling
func RenderPrompt(playerSymbol string, isFirstMove bool) string {
	var prompt string
	if isFirstMove {
		prompt = fmt.Sprintf("You are %s (go %s)\n", colorX.Render(playerSymbol), map[string]string{"X": "first", "O": "second"}[playerSymbol])
	} else {
		prompt = fmt.Sprintf("Enter move as 'row col' (0-2) or 'quit'")
	}
	return boxStyle.Render(prompt)
}

// RenderAgentMove renders the agent's move
func RenderAgentMove(r, c int, symbol string) string {
	var symbolStyle lipgloss.Style
	if symbol == "X" {
		symbolStyle = colorX
	} else {
		symbolStyle = colorO
	}
	msg := fmt.Sprintf("Agent plays: %d %d (%s)", r, c, symbolStyle.Render(symbol))
	return boxStyle.Render(msg)
}

// RenderClear clears a few lines
func RenderClear(lines int) string {
	return strings.Repeat("\n", lines)
}
