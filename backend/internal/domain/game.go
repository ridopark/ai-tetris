package domain

import (
	"fmt"
	"time"
)

type GameState int

const (
	GameWaiting GameState = iota
	GamePlaying
	GameOver
)

func (s GameState) String() string {
	return [...]string{"waiting", "playing", "over"}[s]
}

// Game is the aggregate root for a Tetris match.
type Game struct {
	ID        string
	Human     *Player
	AI        *Player
	State     GameState
	Winner    string // "human", "ai", or ""
	StartedAt time.Time
}

// NewGame creates a new game with both players initialized.
func NewGame(id string) *Game {
	return &Game{
		ID:    id,
		Human: NewPlayer("human", false),
		AI:    NewPlayer("ai", true),
		State: GameWaiting,
	}
}

// Start transitions the game to playing and spawns initial pieces.
func (g *Game) Start() error {
	if g.State != GameWaiting {
		return fmt.Errorf("game: cannot start from state %s", g.State)
	}
	g.State = GamePlaying
	g.StartedAt = time.Now()
	g.Human.SpawnNext()
	g.AI.SpawnNext()
	return nil
}

// ProcessMove applies a player action to the specified player.
func (g *Game) ProcessMove(playerID string, action Action) (linesCleared int, err error) {
	if g.State != GamePlaying {
		return 0, fmt.Errorf("game: not in playing state")
	}

	player := g.playerByID(playerID)
	if player == nil {
		return 0, fmt.Errorf("game: unknown player %q", playerID)
	}
	if !player.Alive || player.Current == nil {
		return 0, nil
	}

	switch action {
	case ActionLeft:
		g.tryMove(player, -1, 0)
	case ActionRight:
		g.tryMove(player, 1, 0)
	case ActionSoftDrop:
		if g.tryMove(player, 0, 1) {
			player.Score++ // soft drop bonus
		}
	case ActionHardDrop:
		linesCleared = g.hardDrop(player)
	case ActionRotateCW:
		g.rotate(player, true)
	case ActionRotateCCW:
		g.rotate(player, false)
	case ActionHold:
		player.HoldPiece()
	}

	return linesCleared, nil
}

// Tick applies gravity to a player's piece. Returns lines cleared.
func (g *Game) Tick(playerID string) (int, error) {
	if g.State != GamePlaying {
		return 0, fmt.Errorf("game: not in playing state")
	}
	player := g.playerByID(playerID)
	if player == nil || !player.Alive || player.Current == nil {
		return 0, nil
	}

	// Try to move down
	if g.tryMove(player, 0, 1) {
		return 0, nil
	}

	// Piece can't move down -- lock it
	return g.lockPiece(player), nil
}

// SendGarbage sends garbage lines from one player to the other.
func (g *Game) SendGarbage(fromID string, lines int) {
	if lines <= 0 {
		return
	}
	target := g.opponent(fromID)
	if target == nil || !target.Alive {
		return
	}
	target.Board.AddGarbageLines(lines)
	if target.Board.IsTopOut() {
		target.Alive = false
		g.checkGameOver()
	}
}

// CheckGameOver checks if the game should end and sets the winner.
func (g *Game) checkGameOver() {
	if g.State != GamePlaying {
		return
	}
	if !g.Human.Alive && !g.AI.Alive {
		g.State = GameOver
		g.Winner = "" // draw
	} else if !g.Human.Alive {
		g.State = GameOver
		g.Winner = "ai"
	} else if !g.AI.Alive {
		g.State = GameOver
		g.Winner = "human"
	}
}

// Snapshot returns the full game state for SSE streaming.
func (g *Game) Snapshot() GameTickPayload {
	return GameTickPayload{
		GameID: g.ID,
		Human:  SnapshotPlayer(g.Human),
		AI:     SnapshotPlayer(g.AI),
		State:  g.State.String(),
		Winner: g.Winner,
	}
}

func (g *Game) playerByID(id string) *Player {
	switch id {
	case "human":
		return g.Human
	case "ai":
		return g.AI
	}
	return nil
}

func (g *Game) opponent(id string) *Player {
	switch id {
	case "human":
		return g.AI
	case "ai":
		return g.Human
	}
	return nil
}

func (g *Game) tryMove(p *Player, dx, dy int) bool {
	moved := *p.Current
	moved.X += dx
	moved.Y += dy
	if p.Board.IsValid(moved) {
		*p.Current = moved
		return true
	}
	return false
}

func (g *Game) rotate(p *Player, clockwise bool) bool {
	piece := *p.Current
	oldRot := piece.Rotation
	if clockwise {
		piece.Rotation = (piece.Rotation + 1) % 4
	} else {
		piece.Rotation = (piece.Rotation + 3) % 4
	}

	// Try base rotation
	if p.Board.IsValid(piece) {
		*p.Current = piece
		return true
	}

	// Try wall kicks
	var kicks [4][2]int
	if piece.Type == PieceI {
		if clockwise {
			kicks = WallKicksI[oldRot]
		} else {
			kicks = WallKicksCCWI[oldRot]
		}
	} else {
		if clockwise {
			kicks = WallKicksJLSTZ[oldRot]
		} else {
			kicks = WallKicksCCWJLSTZ[oldRot]
		}
	}

	for _, kick := range kicks {
		kicked := piece
		kicked.X += kick[0]
		kicked.Y -= kick[1] // SRS uses inverted Y for kicks
		if p.Board.IsValid(kicked) {
			*p.Current = kicked
			return true
		}
	}

	return false
}

func (g *Game) hardDrop(p *Player) int {
	for g.tryMove(p, 0, 1) {
		p.Score += 2 // hard drop bonus per row
	}
	return g.lockPiece(p)
}

func (g *Game) lockPiece(p *Player) int {
	cleared := p.LockAndClear()
	if cleared > 0 {
		garbage := GarbageLines(cleared)
		g.SendGarbage(p.ID, garbage)
	}
	if !p.Alive {
		// Player died from garbage
		g.checkGameOver()
		return cleared
	}
	if !p.SpawnNext() {
		// Can't spawn next piece -- board is full
		g.checkGameOver()
	}
	return cleared
}
