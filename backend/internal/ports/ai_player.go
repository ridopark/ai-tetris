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

// AIFactory creates an AIPlayer for a given difficulty level (1-10).
type AIFactory interface {
	ForDifficulty(difficulty int) AIPlayer
	AIMode() string // "haiku" or "heuristic"
}
