package ai

import (
	"context"
	"testing"

	"github.com/ridopark/ai-tetris/backend/internal/domain"
)

func TestHeuristicAIChoosesValidPlacement(t *testing.T) {
	h := NewHeuristicAI(DefaultWeights(), 10)
	board := domain.Board{}

	for pt := domain.PieceI; pt < domain.PieceCount; pt++ {
		placement, err := h.ChooseMove(context.Background(), board, pt)
		if err != nil {
			t.Errorf("piece %s: unexpected error: %v", pt, err)
			continue
		}
		// Verify the placement is valid
		piece := domain.Piece{Type: pt, Rotation: placement.Rotation, X: placement.X, Y: 0}
		if !board.IsValid(piece) {
			t.Errorf("piece %s: placement rot=%d x=%d is invalid", pt, placement.Rotation, placement.X)
		}
	}
}

func TestHeuristicAIPrefersLineClear(t *testing.T) {
	h := NewHeuristicAI(DefaultWeights(), 10)
	board := domain.Board{}

	// Fill bottom row except col 0-3 (I piece horizontal can fill it)
	for col := 4; col < domain.BoardWidth; col++ {
		board.Cells[19][col] = 1
	}

	// I piece should be placed to complete the line
	placement, err := h.ChooseMove(context.Background(), board, domain.PieceI)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify it actually clears the line
	piece := domain.Piece{Type: domain.PieceI, Rotation: placement.Rotation, X: placement.X, Y: 0}
	// Drop it
	for {
		piece.Y++
		if !board.IsValid(piece) {
			piece.Y--
			break
		}
	}
	sim := board.Clone()
	sim.Lock(piece)
	cleared := sim.ClearLines()
	if cleared == 0 {
		t.Errorf("heuristic should prefer placement that clears a line, got rot=%d x=%d", placement.Rotation, placement.X)
	}
}

func TestHeuristicAIAvoidsHoles(t *testing.T) {
	h := NewHeuristicAI(DefaultWeights(), 10)
	board := domain.Board{}

	// Place the O piece on an empty board -- should go flat, not create holes
	placement, err := h.ChooseMove(context.Background(), board, domain.PieceO)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	piece := domain.Piece{Type: domain.PieceO, Rotation: placement.Rotation, X: placement.X, Y: 0}
	for {
		piece.Y++
		if !board.IsValid(piece) {
			piece.Y--
			break
		}
	}
	sim := board.Clone()
	sim.Lock(piece)
	holes := sim.Holes()
	if holes != 0 {
		t.Errorf("placement on empty board should create 0 holes, got %d", holes)
	}
}
