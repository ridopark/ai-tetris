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
// Difficulty 1-10: at 10 always picks the best move, at 1 picks randomly from the top 80%.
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

func (h *HeuristicAI) ChooseMove(_ context.Context, board domain.Board, pieceType domain.PieceType) (ports.Placement, error) {
	var candidates []scoredPlacement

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

			score := h.evaluate(&sim, cleared)
			candidates = append(candidates, scoredPlacement{
				placement: ports.Placement{Rotation: rot, X: x},
				score:     score,
			})
		}
	}

	if len(candidates) == 0 {
		return ports.Placement{}, nil
	}

	// Sort by score descending
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].score > candidates[j].score
	})

	// At difficulty 10, always pick the best.
	// At lower difficulty, pick randomly from the top N candidates.
	// topN ranges from 1 (difficulty 10) to ~40% of candidates (difficulty 1).
	topN := 1
	if h.Difficulty < 10 {
		frac := 1.0 - float64(h.Difficulty-1)/9.0 // 1.0 at diff=1, 0.0 at diff=10
		topN = int(math.Max(2, math.Ceil(frac*float64(len(candidates))*0.4)))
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
