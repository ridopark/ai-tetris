package ai

import (
	"strings"
	"testing"

	"github.com/ridopark/ai-tetris/backend/internal/domain"
	"github.com/rs/zerolog"
)

func TestDistinctOutcomesDropsDuplicateBoards(t *testing.T) {
	// O looks the same in every rotation: 9 columns, not 36 placements.
	if got := len(distinctOutcomes(domain.Board{}, domain.PieceO)); got != 9 {
		t.Errorf("O piece on empty board: got %d options, want 9", got)
	}
}

func TestParseResponseMapsOptionToPlacement(t *testing.T) {
	l := NewLLMAI("", "test-model", false, zerolog.Nop())
	options := distinctOutcomes(domain.Board{}, domain.PieceT)

	got, err := l.parseResponse(`{"option":3}`, options)
	if err != nil {
		t.Fatal(err)
	}
	if got != options[3].placement {
		t.Errorf("got %+v, want %+v", got, options[3].placement)
	}

	for _, bad := range []string{`{"option":-1}`, `{"option":999}`, "no json"} {
		if _, err := l.parseResponse(bad, options); err == nil {
			t.Errorf("%s: expected an error", bad)
		}
	}
}

func TestBuildPromptListsOutcomes(t *testing.T) {
	l := NewLLMAI("", "test-model", false, zerolog.Nop())
	var board domain.Board
	for col := 0; col < domain.BoardWidth-4; col++ {
		board.Cells[domain.BoardHeight-1][col] = 1
	}
	options := distinctOutcomes(board, domain.PieceI)

	prompt := l.buildPrompt(board, domain.PieceI, options)

	for _, want := range []string{"######....\n", "Column heights x=0..9: 1 1 1 1 1 1 0 0 0 0", "cleared=1 holes=0 heights=0 0 0 0 0 0 0 0 0 0\n"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("prompt missing %q:\n%s", want, prompt)
		}
	}
	if got := strings.Count(prompt, "\noption "); got != len(options) {
		t.Errorf("prompt lists %d options, want %d", got, len(options))
	}
}
