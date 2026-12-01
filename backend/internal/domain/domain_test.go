package domain

import (
	"testing"
)

func TestPieceCells(t *testing.T) {
	p := Piece{Type: PieceI, Rotation: 0, X: 3, Y: 0}
	cells := p.Cells()
	// I piece horizontal at row 0, cols 3-6
	expected := [4][2]int{{0, 3}, {0, 4}, {0, 5}, {0, 6}}
	if cells != expected {
		t.Errorf("I piece cells: got %v, want %v", cells, expected)
	}
}

func TestPieceCellsRotation(t *testing.T) {
	p := Piece{Type: PieceT, Rotation: 0, X: 3, Y: 0}
	cells := p.Cells()
	// T piece: top-center + full second row
	expected := [4][2]int{{0, 4}, {1, 3}, {1, 4}, {1, 5}}
	if cells != expected {
		t.Errorf("T piece rot 0: got %v, want %v", cells, expected)
	}
}

func TestBoardIsValid(t *testing.T) {
	b := Board{}
	p := Piece{Type: PieceO, Rotation: 0, X: 4, Y: 0}
	if !b.IsValid(p) {
		t.Error("O piece should be valid on empty board")
	}

	// Place piece out of bounds
	p2 := Piece{Type: PieceI, Rotation: 0, X: 8, Y: 0}
	if b.IsValid(p2) {
		t.Error("I piece at x=8 should be out of bounds")
	}
}

func TestBoardIsValidCollision(t *testing.T) {
	b := Board{}
	b.Cells[19][5] = 1 // block at bottom row
	p := Piece{Type: PieceO, Rotation: 0, X: 4, Y: 18}
	// O piece at (18,4) occupies (18,4),(18,5),(19,4),(19,5)
	if b.IsValid(p) {
		t.Error("O piece should collide with existing block")
	}
}

func TestBoardLock(t *testing.T) {
	b := Board{}
	p := Piece{Type: PieceO, Rotation: 0, X: 4, Y: 18}
	b.Lock(p)
	if b.Cells[18][4] != 2 || b.Cells[18][5] != 2 || b.Cells[19][4] != 2 || b.Cells[19][5] != 2 {
		t.Error("O piece should be locked with color 2 (PieceO+1)")
	}
}

func TestBoardClearLines(t *testing.T) {
	b := Board{}
	// Fill bottom row completely
	for col := 0; col < BoardWidth; col++ {
		b.Cells[19][col] = 1
	}
	// Put something in row 18
	b.Cells[18][0] = 2

	cleared := b.ClearLines()
	if cleared != 1 {
		t.Errorf("expected 1 line cleared, got %d", cleared)
	}
	// Row 18's block should have shifted down to row 19
	if b.Cells[19][0] != 2 {
		t.Error("row 18 should have shifted to row 19")
	}
	// Row 18 should now be empty
	if b.Cells[18][0] != 0 {
		t.Error("row 18 should be empty after shift")
	}
}

func TestBoardClearMultipleLines(t *testing.T) {
	b := Board{}
	// Fill bottom 4 rows
	for row := 16; row < 20; row++ {
		for col := 0; col < BoardWidth; col++ {
			b.Cells[row][col] = 1
		}
	}
	cleared := b.ClearLines()
	if cleared != 4 {
		t.Errorf("expected 4 lines cleared (Tetris), got %d", cleared)
	}
}

func TestBoardAddGarbageLines(t *testing.T) {
	b := Board{}
	b.Cells[19][5] = 1 // existing block at bottom
	b.AddGarbageLines(2)
	// Original block should have shifted up by 2
	if b.Cells[17][5] != 1 {
		t.Error("existing block should have shifted up by 2")
	}
	// Bottom 2 rows should be garbage (mostly 8s with one gap each)
	for row := 18; row < 20; row++ {
		gapCount := 0
		filledCount := 0
		for col := 0; col < BoardWidth; col++ {
			if b.Cells[row][col] == 0 {
				gapCount++
			} else if b.Cells[row][col] == 8 {
				filledCount++
			}
		}
		if gapCount != 1 || filledCount != 9 {
			t.Errorf("row %d: expected 1 gap and 9 filled, got %d gap and %d filled", row, gapCount, filledCount)
		}
	}
}

func TestBoardIsTopOut(t *testing.T) {
	b := Board{}
	if b.IsTopOut() {
		t.Error("empty board should not be topped out")
	}
	b.Cells[0][5] = 1
	if !b.IsTopOut() {
		t.Error("board with block in row 0 should be topped out")
	}
}

func TestBoardMetrics(t *testing.T) {
	b := Board{}
	// Build a simple structure
	b.Cells[19][0] = 1
	b.Cells[18][0] = 1
	b.Cells[19][1] = 1

	if h := b.ColumnHeight(0); h != 2 {
		t.Errorf("column 0 height: got %d, want 2", h)
	}
	if h := b.ColumnHeight(1); h != 1 {
		t.Errorf("column 1 height: got %d, want 1", h)
	}
	if h := b.AggregateHeight(); h != 3 {
		t.Errorf("aggregate height: got %d, want 3", h)
	}
	if bump := b.Bumpiness(); bump != 2 {
		// |2-1| + |1-0| + ... = 1 + 1 + 0*7 = 2
		t.Errorf("bumpiness: got %d, want 2", bump)
	}
}

func TestBoardHoles(t *testing.T) {
	b := Board{}
	b.Cells[18][0] = 1 // block at row 18
	// row 19, col 0 is empty -- that's a hole
	if holes := b.Holes(); holes != 1 {
		t.Errorf("holes: got %d, want 1", holes)
	}
}

func TestCalcScore(t *testing.T) {
	tests := []struct {
		lines int
		level int
		want  int
	}{
		{1, 0, 100},
		{2, 0, 300},
		{3, 0, 500},
		{4, 0, 800},
		{1, 5, 600},
		{4, 9, 8000},
		{0, 0, 0},
	}
	for _, tt := range tests {
		got := CalcScore(tt.lines, tt.level)
		if got != tt.want {
			t.Errorf("CalcScore(%d, %d) = %d, want %d", tt.lines, tt.level, got, tt.want)
		}
	}
}

func TestGarbageLines(t *testing.T) {
	tests := []struct {
		lines int
		want  int
	}{
		{0, 0}, {1, 0}, {2, 1}, {3, 2}, {4, 4},
	}
	for _, tt := range tests {
		got := GarbageLines(tt.lines)
		if got != tt.want {
			t.Errorf("GarbageLines(%d) = %d, want %d", tt.lines, got, tt.want)
		}
	}
}

func TestPlayerNextQueue(t *testing.T) {
	p := NewPlayer("test", false)
	if len(p.NextQueue) != NextQueueSize {
		t.Errorf("expected next queue size %d, got %d", NextQueueSize, len(p.NextQueue))
	}
	// All queue entries should be valid piece types
	for i, pt := range p.NextQueue {
		if pt < PieceI || pt > PieceL {
			t.Errorf("queue[%d] = %d, not a valid piece type", i, pt)
		}
	}
}

func TestPlayerLockAndClear(t *testing.T) {
	p := NewPlayer("test", false)
	// Fill bottom row except col 0
	for col := 1; col < BoardWidth; col++ {
		p.Board.Cells[19][col] = 1
	}
	p.Board.Cells[19][0] = 1
	// Now row 19 is full
	p.Current = &Piece{Type: PieceT, Rotation: 0, X: 3, Y: 16}
	cleared := p.LockAndClear()
	if cleared != 1 {
		t.Errorf("expected 1 line cleared, got %d", cleared)
	}
	if p.LinesCleared != 1 {
		t.Errorf("player lines cleared: got %d, want 1", p.LinesCleared)
	}
	if p.Score != 100 {
		t.Errorf("player score: got %d, want 100", p.Score)
	}
}

func TestGameStartAndMove(t *testing.T) {
	g := NewGame("test", []string{"ai"})
	if err := g.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	if g.State != GamePlaying {
		t.Error("game should be in playing state")
	}
	if g.Human().Current == nil {
		t.Error("human should have a current piece")
	}
	if g.Player("ai").Current == nil {
		t.Error("AI should have a current piece")
	}

	// Move human piece left
	_, err := g.ProcessMove("human", ActionLeft)
	if err != nil {
		t.Errorf("ProcessMove failed: %v", err)
	}
}

func TestGameTick(t *testing.T) {
	g := NewGame("test", []string{"ai"})
	g.Start()
	origY := g.Human().Current.Y
	g.Tick("human")
	if g.Human().Current != nil && g.Human().Current.Y != origY+1 {
		t.Error("piece should have moved down by 1 after tick")
	}
}

func TestGameSnapshot(t *testing.T) {
	g := NewGame("test", []string{"ai"})
	g.Start()
	snap := g.Snapshot()
	if snap.GameID != "test" {
		t.Errorf("snapshot gameId: got %q, want %q", snap.GameID, "test")
	}
	if snap.State != "playing" {
		t.Errorf("snapshot state: got %q, want %q", snap.State, "playing")
	}
	if len(snap.Players) != 2 || snap.Players[0].ID != HumanID || snap.Players[1].ID != "ai" {
		t.Fatalf("snapshot players: got %+v, want human then ai", snap.Players)
	}
	if !snap.Players[0].Alive || !snap.Players[1].Alive {
		t.Error("both players should be alive")
	}
}

func TestSendGarbageHitsOneLivingOpponent(t *testing.T) {
	g := NewGame("test", []string{"a", "b", "c"})
	g.Start()
	g.Player("b").Alive = false

	g.SendGarbage(HumanID, 2)

	hit := 0
	for _, p := range g.Players {
		if p.Board.Cells[BoardHeight-1] == [BoardWidth]int{} {
			continue
		}
		hit++
		if p.ID == HumanID || p.ID == "b" {
			t.Errorf("garbage landed on %q, want a living opponent", p.ID)
		}
	}
	if hit != 1 {
		t.Errorf("garbage landed on %d boards, want 1", hit)
	}
}

func TestGameOver(t *testing.T) {
	tests := []struct {
		name       string
		dead       []string
		scores     map[string]int
		wantState  GameState
		wantWinner string
	}{
		{"one bot out, human still has opponents", []string{"a"}, nil, GamePlaying, ""},
		{"human is last standing", []string{"a", "b"}, nil, GameOver, HumanID},
		{"human out, best surviving bot wins", []string{HumanID}, map[string]int{"a": 10, "b": 30}, GameOver, "b"},
		{"everyone out is a draw", []string{HumanID, "a", "b"}, nil, GameOver, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := NewGame("test", []string{"a", "b"})
			g.Start()
			for id, score := range tt.scores {
				g.Player(id).Score = score
			}
			for _, id := range tt.dead {
				g.Player(id).Alive = false
			}
			g.checkGameOver()
			if g.State != tt.wantState || g.Winner != tt.wantWinner {
				t.Errorf("got state %s winner %q, want state %s winner %q", g.State, g.Winner, tt.wantState, tt.wantWinner)
			}
		})
	}
}
