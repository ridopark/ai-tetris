package ai

import (
	"context"
	"fmt"
	"sync/atomic"

	"github.com/ridopark/ai-tetris/backend/internal/domain"
	"github.com/ridopark/ai-tetris/backend/internal/ports"
	"github.com/rs/zerolog"
)

// llmModel is one LLM opponent. healthy outlives individual games so
// failure/recovery notifications fire once per transition.
type llmModel struct {
	id      string
	name    string
	llm     *LLMAI
	healthy atomic.Bool
}

// HybridAI builds the opponent roster: one player per LLM model (when an API
// key is configured) plus a pure heuristic player.
type HybridAI struct {
	models   []*llmModel
	log      zerolog.Logger
	notifier ports.Notifier
}

func NewHybridAI(apiKey string, discordNotifier ports.Notifier, log zerolog.Logger) *HybridAI {
	h := &HybridAI{
		log:      log.With().Str("component", "hybrid-ai").Logger(),
		notifier: discordNotifier,
	}
	for _, m := range []struct {
		id, name, model string
		thinking        bool
	}{
		{"haiku", "Claude Haiku", "claude-haiku-5-5", false},
		{"haiku-thinking", "Claude Haiku (thinking)", "claude-haiku-5-5", true},
	} {
		model := &llmModel{id: m.id, name: m.name, llm: NewLLMAI(apiKey, m.model, m.thinking, log)}
		model.healthy.Store(true)
		h.models = append(h.models, model)
	}
	return h
}

// NewHeuristicOnly creates a HybridAI with no LLM opponents (no API key needed).
func NewHeuristicOnly(discordNotifier ports.Notifier, log zerolog.Logger) *HybridAI {
	return &HybridAI{
		log:      log.With().Str("component", "heuristic-ai").Logger(),
		notifier: discordNotifier,
	}
}

func (h *HybridAI) Opponents(difficulty int) []ports.Opponent {
	opponents := make([]ports.Opponent, 0, len(h.models)+1)
	for _, m := range h.models {
		opponents = append(opponents, ports.Opponent{
			ID:     m.id,
			Player: &llmPlayer{hybrid: h, model: m, fallback: NewHeuristicAI(DefaultWeights(), difficulty)},
		})
	}
	return append(opponents, ports.Opponent{
		ID:     "heuristic",
		Player: NewHeuristicAI(DefaultWeights(), difficulty),
	})
}

// llmPlayer asks its model for every move and uses the heuristic for any move the model fails.
type llmPlayer struct {
	hybrid   *HybridAI
	model    *llmModel
	fallback *HeuristicAI
}

func (p *llmPlayer) ChooseMove(ctx context.Context, board domain.Board, piece domain.PieceType) (ports.Placement, error) {
	placement, err := p.model.llm.ChooseMove(ctx, board, piece)
	if err == nil {
		if p.model.healthy.CompareAndSwap(false, true) && p.hybrid.notifier != nil {
			p.hybrid.notifier.Send(ctx, "llm-recovery-"+p.model.id,
				fmt.Sprintf("✅ **%s is back online**\nAI brain switched from heuristic to LLM mode.", p.model.name),
				0x2ecc71)
		}
		return placement, nil
	}
	// The game ended mid-call; that says nothing about the model's health.
	if ctx.Err() != nil {
		return ports.Placement{}, ctx.Err()
	}
	if p.model.healthy.CompareAndSwap(true, false) {
		p.hybrid.log.Warn().Err(err).Str("model", p.model.id).Msg("LLM failed, switching to heuristic fallback")
		if p.hybrid.notifier != nil {
			p.hybrid.notifier.Send(ctx, "llm-failure-"+p.model.id,
				fmt.Sprintf("🤖 **%s AI is down**\nFalling back to heuristic mode.\nError: `%s`", p.model.name, err.Error()),
				0xe74c3c)
		}
	}
	return p.fallback.ChooseMove(ctx, board, piece)
}
