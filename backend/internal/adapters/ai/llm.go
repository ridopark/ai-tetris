package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/ridopark/ai-tetris/backend/internal/domain"
	"github.com/ridopark/ai-tetris/backend/internal/ports"
	"github.com/rs/zerolog"
)

const llmTimeout = 3 * time.Second

// LLMAI uses Claude Haiku to decide piece placement.
type LLMAI struct {
	apiKey     string
	model      string
	httpClient *http.Client
	log        zerolog.Logger
}

func NewLLMAI(apiKey string, log zerolog.Logger) *LLMAI {
	model := "claude-haiku-4-5-20251001"
	return &LLMAI{
		apiKey: apiKey,
		model:  model,
		httpClient: &http.Client{
			Timeout: llmTimeout,
		},
		log: log.With().Str("component", "llm-ai").Logger(),
	}
}

type anthropicRequest struct {
	Model     string             `json:"model"`
	MaxTokens int                `json:"max_tokens"`
	System    string             `json:"system,omitempty"`
	Messages  []anthropicMessage `json:"messages"`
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

type llmPlacement struct {
	Rotation int `json:"rotation"`
	X        int `json:"x"`
}

func (l *LLMAI) ChooseMove(ctx context.Context, board domain.Board, pieceType domain.PieceType) (ports.Placement, error) {
	prompt := l.buildPrompt(board, pieceType)

	reqBody := anthropicRequest{
		Model:     l.model,
		MaxTokens: 30,
		System:    "You are a Tetris AI. Output ONLY valid JSON: {\"rotation\":N,\"x\":N}. No text, no explanation, no markdown.",
		Messages: []anthropicMessage{
			{Role: "user", Content: prompt},
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return ports.Placement{}, fmt.Errorf("llm: marshal request: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, llmTimeout)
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

	if len(apiResp.Content) == 0 {
		return ports.Placement{}, fmt.Errorf("llm: empty response")
	}

	return l.parseResponse(apiResp.Content[0].Text, board, pieceType)
}

func (l *LLMAI) buildPrompt(board domain.Board, pieceType domain.PieceType) string {
	var sb strings.Builder

	// Only show the bottom 8 rows to save tokens (top rows are usually empty)
	sb.WriteString("Tetris board (bottom 8 rows, '.'=empty '#'=filled):\n")
	startRow := domain.BoardHeight - 8
	for row := startRow; row < domain.BoardHeight; row++ {
		for col := 0; col < domain.BoardWidth; col++ {
			if board.Cells[row][col] == 0 {
				sb.WriteByte('.')
			} else {
				sb.WriteByte('#')
			}
		}
		sb.WriteByte('\n')
	}

	sb.WriteString(fmt.Sprintf("Piece: %s. Rotations 0-3, X=left column (0-9).\n", pieceType.String()))
	sb.WriteString("Reply ONLY: {\"rotation\":N,\"x\":N}")

	return sb.String()
}

func (l *LLMAI) parseResponse(text string, board domain.Board, pieceType domain.PieceType) (ports.Placement, error) {
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start == -1 || end == -1 || end <= start {
		return ports.Placement{}, fmt.Errorf("llm: no JSON found in response: %q", text)
	}

	var placement llmPlacement
	if err := json.Unmarshal([]byte(text[start:end+1]), &placement); err != nil {
		return ports.Placement{}, fmt.Errorf("llm: parse placement: %w", err)
	}

	placement.Rotation = ((placement.Rotation % 4) + 4) % 4

	// Try the exact placement first
	piece := domain.Piece{Type: pieceType, Rotation: placement.Rotation, X: placement.X, Y: 0}
	if board.IsValid(piece) {
		return ports.Placement{Rotation: placement.Rotation, X: placement.X}, nil
	}

	// If invalid, try nearby X positions (LLM sometimes off by 1-2)
	for dx := 1; dx <= 3; dx++ {
		for _, d := range []int{-dx, dx} {
			piece.X = placement.X + d
			if board.IsValid(piece) {
				return ports.Placement{Rotation: placement.Rotation, X: piece.X}, nil
			}
		}
	}

	return ports.Placement{}, fmt.Errorf("llm: no valid placement near rot=%d x=%d", placement.Rotation, placement.X)
}
