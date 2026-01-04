package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"strconv"
)

type Player struct {
	Symbol       int64
	Epsilon      float64
	Alpha        float64
	ValueTable   map[int64]float64
	History      []int64
	TotalUpdates int
	TotalChange  float64
}

func NewPlayer(symbol int64, epsilon, alpha float64) *Player {
	return &Player{
		Symbol:     symbol,
		Epsilon:    epsilon,
		Alpha:      alpha,
		ValueTable: make(map[int64]float64),
		History:    []int64{},
	}
}

func (p *Player) Act(board *Board) (int, int) {
	type Move struct{ r, c, hash int }
	possibleMoves := make([]Move, 0, 9)
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if board.states[i][j] == EmptyCell {
				board.states[i][j] = CellState(p.Symbol)
				hash := board.calculateState(board.states)
				possibleMoves = append(possibleMoves, Move{i, j, int(hash)})
				board.states[i][j] = EmptyCell
			}
		}
	}
	if len(possibleMoves) == 0 {
		return -1, -1
	}
	if rand.Float64() < p.Epsilon {
		move := possibleMoves[rand.Intn(len(possibleMoves))]
		p.History = append(p.History, int64(move.hash))
		return move.r, move.c
	}
	var bestValue float64 = -1
	var bestMove Move
	for _, move := range possibleMoves {
		value, exists := p.ValueTable[int64(move.hash)]
		if !exists {
			value = 0.5
		}
		if value > bestValue {
			bestValue = value
			bestMove = move
		}
	}
	p.History = append(p.History, int64(bestMove.hash))
	return bestMove.r, bestMove.c
}

func (p *Player) UpdateValueTable(reward float64) float64 {
	episodeChange := 0.0
	for i := len(p.History) - 1; i >= 0; i-- {
		state := p.History[i]
		oldValue := p.ValueTable[state]
		newValue := oldValue + p.Alpha*(reward-oldValue)
		p.ValueTable[state] = newValue
		delta := newValue - oldValue
		if delta < 0 {
			delta = -delta
		}
		episodeChange += delta
		reward = newValue
	}
	p.TotalUpdates++
	p.TotalChange = (p.TotalChange*(float64(p.TotalUpdates-1)) + episodeChange) / float64(p.TotalUpdates)
	p.History = []int64{}
	return episodeChange
}

func (p *Player) persistValueTable() {
	outputFile, err := os.Create("value_table_player_" + strconv.FormatInt(p.Symbol, 10) + ".json")
	if err != nil {
		panic(err)
	}
	defer outputFile.Close()

	data, _ := json.Marshal(p.ValueTable)
	outputFile.Write(data)
}

func (p *Player) loadPolicy() bool {
	filename := "value_table_player_" + strconv.FormatInt(p.Symbol, 10) + ".json"
	inputFile, err := os.Open(filename)
	if err != nil {
		return false
	}
	defer inputFile.Close()

	data, err := os.ReadFile(filename)
	if err != nil {
		return false
	}

	err = json.Unmarshal(data, &p.ValueTable)
	if err != nil {
		return false
	}

	fmt.Printf("Loaded policy for Player %d (%d states)\n", p.Symbol, len(p.ValueTable))
	return true
}
