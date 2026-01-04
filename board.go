package main

import "fmt"

type CellState int64

type GameState int

const (
	EmptyCell CellState = 0
	PlayerX   CellState = 1
	PlayerO   CellState = 2
)

const (
	Ongoing GameState = iota
	Draw
	XWins
	OWins
)

type Board struct {
	states       [3][3]CellState
	currentState CellState
}

func NewBoard() *Board {
	return &Board{}
}

func (b *Board) GetStates() [3][3]CellState {
	return b.states
}

func (b *Board) SetState(state CellState) {
	b.currentState = state
}

func (b *Board) UpdateState(x, y int, move CellState) {
	b.states[x][y] = move
	b.currentState = b.calculateState(b.states)
}

func (b *Board) calculateState(states [3][3]CellState) CellState {
	var state CellState = 0
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			state = state*3 + states[i][j]
		}
	}
	return state
}

func (b *Board) CheckWinner() GameState {
	s := b.states
	for i := 0; i < 3; i++ {
		if s[i][0] != EmptyCell && s[i][0] == s[i][1] && s[i][1] == s[i][2] {
			if s[i][0] == PlayerX {
				return XWins
			}
			return OWins
		}
	}
	for j := 0; j < 3; j++ {
		if s[0][j] != EmptyCell && s[0][j] == s[1][j] && s[1][j] == s[2][j] {
			if s[0][j] == PlayerX {
				return XWins
			}
			return OWins
		}
	}
	if s[0][0] != EmptyCell && s[0][0] == s[1][1] && s[1][1] == s[2][2] {
		if s[0][0] == PlayerX {
			return XWins
		}
		return OWins
	}
	if s[0][2] != EmptyCell && s[0][2] == s[1][1] && s[1][1] == s[2][0] {
		if s[0][2] == PlayerX {
			return XWins
		}
		return OWins
	}
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if s[i][j] == EmptyCell {
				return Ongoing
			}
		}
	}
	return Draw
}

func (b *Board) Print() {
	fmt.Print(RenderBoard(b))
}

func GetCellFromHash(hash int64, x, y int) int64 {
	idx := x*3 + y
	power := 8 - idx
	var divisor int64 = 1
	for i := 0; i < power; i++ {
		divisor *= 3
	}
	return (hash / divisor) % 3
}
