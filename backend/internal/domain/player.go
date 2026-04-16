package domain

import (
	"math/rand"
)

const NextQueueSize = 5

// Player represents one side of a Tetris game (human or AI).
type Player struct {
	ID           string
	Board        Board
	Current      *Piece
	NextQueue    []PieceType // upcoming pieces (up to NextQueueSize)
	Hold         *PieceType
	HoldUsed     bool
	Score        int
	Level        int
	LinesCleared int
	PiecesPlaced int
	Bag          []PieceType
	IsAI         bool
	Alive        bool
}

// NewPlayer creates a new player with an initialized piece bag.
func NewPlayer(id string, isAI bool) *Player {
	p := &Player{
		ID:    id,
		IsAI:  isAI,
		Alive: true,
		Bag:   make([]PieceType, 0, PieceCount),
	}
	p.refillBag()
	p.NextQueue = make([]PieceType, NextQueueSize)
	for i := 0; i < NextQueueSize; i++ {
		p.NextQueue[i] = p.nextFromBag()
	}
	return p
}

// SpawnNext spawns the next piece from the queue at the top of the board.
// Returns false if the new piece immediately collides (game over).
func (p *Player) SpawnNext() bool {
	next := p.NextQueue[0]
	p.NextQueue = append(p.NextQueue[1:], p.nextFromBag())
	piece := SpawnPiece(next)
	if !p.Board.IsValid(piece) {
		p.Alive = false
		return false
	}
	p.Current = &piece
	p.HoldUsed = false
	return true
}

// HoldPiece swaps the current piece with the hold piece.
// Can only be used once per piece drop.
func (p *Player) HoldPiece() bool {
	if p.HoldUsed || p.Current == nil {
		return false
	}
	p.HoldUsed = true
	currentType := p.Current.Type
	if p.Hold == nil {
		p.Hold = &currentType
		next := p.NextQueue[0]
		p.NextQueue = append(p.NextQueue[1:], p.nextFromBag())
		piece := SpawnPiece(next)
		p.Current = &piece
	} else {
		holdType := *p.Hold
		p.Hold = &currentType
		piece := SpawnPiece(holdType)
		p.Current = &piece
	}
	return true
}

// LockAndClear locks the current piece, clears lines, updates score, and returns lines cleared.
func (p *Player) LockAndClear() int {
	if p.Current == nil {
		return 0
	}
	p.Board.Lock(*p.Current)
	p.Current = nil
	p.PiecesPlaced++
	cleared := p.Board.ClearLines()
	if cleared > 0 {
		p.LinesCleared += cleared
		p.Score += CalcScore(cleared, p.Level)
		p.Level = p.LinesCleared / 10
	}
	return cleared
}

func (p *Player) refillBag() {
	p.Bag = make([]PieceType, PieceCount)
	for i := 0; i < PieceCount; i++ {
		p.Bag[i] = PieceType(i)
	}
	rand.Shuffle(len(p.Bag), func(i, j int) {
		p.Bag[i], p.Bag[j] = p.Bag[j], p.Bag[i]
	})
}

func (p *Player) nextFromBag() PieceType {
	if len(p.Bag) == 0 {
		p.refillBag()
	}
	t := p.Bag[0]
	p.Bag = p.Bag[1:]
	return t
}
