package ports

import (
	"context"

	"github.com/ridopark/ai-tetris/backend/internal/domain"
)

// Placement represents where the AI wants to place a piece.
type Placement struct {
	Rotation int
	X        int
}

// AIPlayer decides where to place a piece given the current board state.
type AIPlayer interface {
	ChooseMove(ctx context.Context, board domain.Board, piece domain.PieceType) (Placement, error)
}

// Opponent is one AI-controlled player in a game.
type Opponent struct {
	ID     string
	Player AIPlayer
}

// AIFactory builds the AI opponents for a game at a given difficulty level (1-10).
type AIFactory interface {
	Opponents(difficulty int) []Opponent
}
