package ai

import (
	"context"
	"math"
	"math/rand"
	"sort"

	"github.com/ridopark/ai-tetris/backend/internal/domain"
	"github.com/ridopark/ai-tetris/backend/internal/ports"
)

// AIWeights controls the heuristic evaluation function.
type AIWeights struct {
	AggregateHeight float64
	CompleteLines   float64
	Holes           float64
	Bumpiness       float64
}

// DefaultWeights returns tuned weights for a competitive but beatable AI.
func DefaultWeights() AIWeights {
	return AIWeights{
		AggregateHeight: -0.510066,
		CompleteLines:   0.760666,
		Holes:           -0.35663,
		Bumpiness:       -0.184483,
	}
}

type scoredPlacement struct {
	placement ports.Placement
	score     float64
}

// HeuristicAI evaluates all possible placements and picks one based on difficulty.
// Difficulty 8+: always picks the best move. Lower difficulties pick randomly from top candidates.
type HeuristicAI struct {
	Weights    AIWeights
	Difficulty int // 1-10
}

func NewHeuristicAI(weights AIWeights, difficulty int) *HeuristicAI {
	if difficulty < 1 {
		difficulty = 1
	}
	if difficulty > 10 {
		difficulty = 10
	}
	return &HeuristicAI{Weights: weights, Difficulty: difficulty}
}

// outcome is the board left behind by hard-dropping a piece at a placement.
type outcome struct {
	placement ports.Placement
	board     domain.Board
	cleared   int
}

func outcomes(board domain.Board, pieceType domain.PieceType) []outcome {
	result := make([]outcome, 0, 56) // 4 rotations * ~14 columns

	for rot := 0; rot < 4; rot++ {
		for x := -2; x < domain.BoardWidth+2; x++ {
			piece := domain.Piece{Type: pieceType, Rotation: rot, X: x, Y: 0}
			if !board.IsValid(piece) {
				continue
			}

			// Hard drop simulation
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

			result = append(result, outcome{
				placement: ports.Placement{Rotation: rot, X: x},
				board:     sim,
				cleared:   cleared,
			})
		}
	}

	return result
}

func (h *HeuristicAI) ChooseMove(_ context.Context, board domain.Board, pieceType domain.PieceType) (ports.Placement, error) {
	all := outcomes(board, pieceType)
	candidates := make([]scoredPlacement, len(all))
	for i := range all {
		candidates[i] = scoredPlacement{
			placement: all[i].placement,
			score:     h.evaluate(&all[i].board, all[i].cleared),
		}
	}

	if len(candidates) == 0 {
		return ports.Placement{}, nil
	}

	// Sort by score descending
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].score > candidates[j].score
	})

	// At difficulty 8+, always pick the best move.
	// At lower difficulty, pick from top N candidates.
	topN := 1
	if h.Difficulty < 8 {
		frac := 1.0 - float64(h.Difficulty-1)/7.0 // 1.0 at diff=1, 0.0 at diff=8
		topN = int(math.Max(2, math.Ceil(frac*float64(len(candidates))*0.2)))
		if topN > len(candidates) {
			topN = len(candidates)
		}
	}

	pick := rand.Intn(topN)
	return candidates[pick].placement, nil
}

func (h *HeuristicAI) evaluate(b *domain.Board, linesCleared int) float64 {
	return h.Weights.AggregateHeight*float64(b.AggregateHeight()) +
		h.Weights.CompleteLines*float64(linesCleared) +
		h.Weights.Holes*float64(b.Holes()) +
		h.Weights.Bumpiness*float64(b.Bumpiness())
}
