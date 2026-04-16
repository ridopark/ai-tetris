package ai

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/ridopark/ai-tetris/backend/internal/adapters/discord"
	"github.com/ridopark/ai-tetris/backend/internal/domain"
	"github.com/ridopark/ai-tetris/backend/internal/ports"
	"github.com/rs/zerolog"
)

// HybridAI tries the LLM first, falls back to heuristic on failure or high speed.
type HybridAI struct {
	llm            *LLMAI
	log            zerolog.Logger
	speedThreshold time.Duration
	apiKey         string
	discord        *discord.Notifier
	llmHealthy     atomic.Bool // tracks LLM state for transition notifications
}

func NewHybridAI(apiKey string, discordNotifier *discord.Notifier, log zerolog.Logger) *HybridAI {
	h := &HybridAI{
		llm:            NewLLMAI(apiKey, log),
		apiKey:         apiKey,
		log:            log.With().Str("component", "hybrid-ai").Logger(),
		speedThreshold: 300 * time.Millisecond,
		discord:        discordNotifier,
	}
	h.llmHealthy.Store(true)
	return h
}

// NewHeuristicOnly creates a HybridAI that only uses heuristics (no API key needed).
func NewHeuristicOnly(discordNotifier *discord.Notifier, log zerolog.Logger) *HybridAI {
	return &HybridAI{
		llm:            nil,
		log:            log.With().Str("component", "heuristic-ai").Logger(),
		speedThreshold: 0,
		discord:        discordNotifier,
	}
}

// HasLLM returns true if the LLM is configured.
func (h *HybridAI) HasLLM() bool {
	return h.llm != nil
}

// AIMode returns "haiku" if LLM is configured, "heuristic" otherwise.
func (h *HybridAI) AIMode() string {
	if h.llm != nil {
		return "haiku"
	}
	return "heuristic"
}

// ForDifficulty creates a difficulty-specific AIPlayer from this HybridAI.
func (h *HybridAI) ForDifficulty(difficulty int) ports.AIPlayer {
	// Use LLM every 4th move to save costs (~75% reduction).
	// At difficulty 10, use every 2nd move for stronger play.
	llmEveryN := 4
	if difficulty >= 10 {
		llmEveryN = 2
	} else if difficulty <= 5 {
		llmEveryN = 6
	}
	return &difficultyAI{
		hybrid:     h,
		heuristic:  NewHeuristicAI(DefaultWeights(), difficulty),
		difficulty: difficulty,
		llmEveryN:  llmEveryN,
	}
}

type difficultyAI struct {
	hybrid     *HybridAI
	heuristic  *HeuristicAI
	difficulty int
	moveCount  int
	llmEveryN  int // Use LLM every Nth move, heuristic for the rest
}

func (d *difficultyAI) ChooseMove(ctx context.Context, board domain.Board, piece domain.PieceType) (ports.Placement, error) {
	d.moveCount++

	// Only call LLM every Nth move to save API costs (~75% reduction)
	useLLM := d.hybrid.llm != nil && (d.moveCount%d.llmEveryN == 0)

	if useLLM {
		placement, err := d.hybrid.llm.ChooseMove(ctx, board, piece)
		if err == nil {
			// LLM recovered -- notify if it was previously failing
			if !d.hybrid.llmHealthy.Load() {
				d.hybrid.llmHealthy.Store(true)
				if d.hybrid.discord != nil {
					d.hybrid.discord.Send(ctx, "llm-recovery",
						"✅ **Claude Haiku is back online**\nAI brain switched from heuristic to LLM mode.",
						discord.ColorGreen)
				}
			}
			return placement, nil
		}
		// LLM failed -- notify once on state transition
		if d.hybrid.llmHealthy.Load() {
			d.hybrid.llmHealthy.Store(false)
			d.hybrid.log.Warn().Err(err).Msg("LLM failed, switching to heuristic fallback")
			if d.hybrid.discord != nil {
				d.hybrid.discord.Send(ctx, "llm-failure",
					fmt.Sprintf("🤖 **Claude Haiku AI is down**\nFalling back to heuristic mode.\nError: `%s`", err.Error()),
					discord.ColorRed)
			}
		}
	}
	return d.heuristic.ChooseMove(ctx, board, piece)
}
