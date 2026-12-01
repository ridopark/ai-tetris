package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ridopark/ai-tetris/backend/internal/domain"
	"github.com/ridopark/ai-tetris/backend/internal/ports"
	"github.com/rs/zerolog"
)

// A thinking move spends a few hundred tokens reasoning before the answer, so
// it gets a larger token budget and more time.
const (
	llmTimeout         = 3 * time.Second
	llmThinkingTimeout = 6 * time.Second
	llmMaxTokens       = 30
	llmThinkingTokens  = 2000
)

// choiceFormat constrains the reply to the bare choice; without it the
// models tend to reason in prose until max_tokens.
var choiceFormat = json.RawMessage(`{"type":"json_schema","schema":{"type":"object","properties":{"option":{"type":"integer"}},"required":["option"],"additionalProperties":false}}`)

// LLMAI uses a Claude model to decide piece placement.
type LLMAI struct {
	apiKey     string
	model      string
	thinking   bool
	httpClient *http.Client
	log        zerolog.Logger
}

// thinking chooses between the model's default thinking and none at all.
func NewLLMAI(apiKey, model string, thinking bool, log zerolog.Logger) *LLMAI {
	return &LLMAI{
		apiKey:     apiKey,
		model:      model,
		thinking:   thinking,
		httpClient: &http.Client{},
		log:        log.With().Str("component", "llm-ai").Logger(),
	}
}

type anthropicRequest struct {
	Model     string             `json:"model"`
	MaxTokens int                `json:"max_tokens"`
	System    string             `json:"system,omitempty"`
	Messages  []anthropicMessage `json:"messages"`

	Thinking     *anthropicThinking    `json:"thinking,omitempty"`
	OutputConfig anthropicOutputConfig `json:"output_config"`
}

type anthropicThinking struct {
	Type string `json:"type"`
}

type anthropicOutputConfig struct {
	Format json.RawMessage `json:"format"`
}

type anthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type anthropicResponse struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
}

type llmChoice struct {
	Option int `json:"option"`
}

func (l *LLMAI) ChooseMove(ctx context.Context, board domain.Board, pieceType domain.PieceType) (ports.Placement, error) {
	options := distinctOutcomes(board, pieceType)
	if len(options) == 0 {
		return ports.Placement{}, nil
	}
	prompt := l.buildPrompt(board, pieceType, options)

	reqBody := anthropicRequest{
		Model:     l.model,
		MaxTokens: llmMaxTokens,
		System:    "You are a Tetris AI. Output ONLY valid JSON: {\"option\":N}. No text, no explanation, no markdown.",
		Messages: []anthropicMessage{
			{Role: "user", Content: prompt},
		},
		OutputConfig: anthropicOutputConfig{Format: choiceFormat},
	}

	timeout := llmTimeout
	if l.thinking {
		reqBody.MaxTokens = llmThinkingTokens
		timeout = llmThinkingTimeout
	} else {
		reqBody.Thinking = &anthropicThinking{Type: "disabled"}
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return ports.Placement{}, fmt.Errorf("llm: marshal request: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	if err != nil {
		return ports.Placement{}, fmt.Errorf("llm: create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", l.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := l.httpClient.Do(req)
	if err != nil {
		return ports.Placement{}, fmt.Errorf("llm: api call: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ports.Placement{}, fmt.Errorf("llm: api returned status %d", resp.StatusCode)
	}

	var apiResp anthropicResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return ports.Placement{}, fmt.Errorf("llm: decode response: %w", err)
	}

	// A thinking block, when present, comes before the text block.
	var text string
	for _, block := range apiResp.Content {
		text += block.Text
	}

	return l.parseResponse(text, options)
}

// distinctOutcomes drops placements that leave the same board as an earlier
// one (symmetric rotations), so the model is not shown duplicate options.
func distinctOutcomes(board domain.Board, pieceType domain.PieceType) []outcome {
	all := outcomes(board, pieceType)
	seen := make(map[domain.Board]bool, len(all))
	distinct := all[:0]
	for _, o := range all {
		if seen[o.board] {
			continue
		}
		seen[o.board] = true
		distinct = append(distinct, o)
	}
	return distinct
}

// minVisibleRows keeps some empty space above a low stack so the model sees the floor in context.
const minVisibleRows = 6

func columnHeights(board *domain.Board) (heights []string, maxHeight int) {
	heights = make([]string, domain.BoardWidth)
	for col := 0; col < domain.BoardWidth; col++ {
		h := board.ColumnHeight(col)
		heights[col] = strconv.Itoa(h)
		maxHeight = max(maxHeight, h)
	}
	return heights, maxHeight
}

func (l *LLMAI) buildPrompt(board domain.Board, pieceType domain.PieceType, options []outcome) string {
	var sb strings.Builder

	heights, maxHeight := columnHeights(&board)
	visibleRows := maxHeight + 2
	if visibleRows < minVisibleRows {
		visibleRows = minVisibleRows
	}
	if visibleRows > domain.BoardHeight {
		visibleRows = domain.BoardHeight
	}

	sb.WriteString("Tetris board, columns x=0..9 left to right, '.'=empty '#'=filled, bottom row last:\n")
	for row := domain.BoardHeight - visibleRows; row < domain.BoardHeight; row++ {
		for col := 0; col < domain.BoardWidth; col++ {
			if board.Cells[row][col] == 0 {
				sb.WriteByte('.')
			} else {
				sb.WriteByte('#')
			}
		}
		sb.WriteByte('\n')
	}
	sb.WriteString("Column heights x=0..9: " + strings.Join(heights, " ") + "\n\n")

	sb.WriteString(fmt.Sprintf("Piece %s can be dropped in these ways. Each option shows the board after the drop: rows cleared, covered empty cells (holes), and column heights x=0..9.\n", pieceType.String()))
	for i := range options {
		after, _ := columnHeights(&options[i].board)
		sb.WriteString(fmt.Sprintf("option %d: cleared=%d holes=%d heights=%s\n", i, options[i].cleared, options[i].board.Holes(), strings.Join(after, " ")))
	}
	sb.WriteString("\nPick the option that clears rows, avoids holes, and keeps the surface flat and low.\n")
	sb.WriteString("Reply ONLY: {\"option\":N}")

	return sb.String()
}

func (l *LLMAI) parseResponse(text string, options []outcome) (ports.Placement, error) {
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start == -1 || end == -1 || end <= start {
		return ports.Placement{}, fmt.Errorf("llm: no JSON found in response: %q", text)
	}

	var choice llmChoice
	if err := json.Unmarshal([]byte(text[start:end+1]), &choice); err != nil {
		return ports.Placement{}, fmt.Errorf("llm: parse choice: %w", err)
	}
	if choice.Option < 0 || choice.Option >= len(options) {
		return ports.Placement{}, fmt.Errorf("llm: option %d out of range (0..%d)", choice.Option, len(options)-1)
	}

	return options[choice.Option].placement, nil
}
