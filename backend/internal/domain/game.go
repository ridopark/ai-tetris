package domain

import (
	"fmt"
	"math/rand"
	"time"
)

const HumanID = "human"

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
	Players   []*Player // Players[0] is the human; the rest are AI opponents
	State     GameState
	Winner    string // winning player ID, or "" for a draw
	StartedAt time.Time
}

// NewGame creates a new game with the human and one AI player per opponent ID.
func NewGame(id string, opponentIDs []string) *Game {
	players := make([]*Player, 0, len(opponentIDs)+1)
	players = append(players, NewPlayer(HumanID, false))
	for _, opponentID := range opponentIDs {
		players = append(players, NewPlayer(opponentID, true))
	}
	return &Game{
		ID:      id,
		Players: players,
		State:   GameWaiting,
	}
}

func (g *Game) Human() *Player {
	return g.Players[0]
}

// Player returns the player with the given ID, or nil.
func (g *Game) Player(id string) *Player {
	for _, p := range g.Players {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// Start transitions the game to playing and spawns initial pieces.
func (g *Game) Start() error {
	if g.State != GameWaiting {
		return fmt.Errorf("game: cannot start from state %s", g.State)
	}
	g.State = GamePlaying
	g.StartedAt = time.Now()
	for _, p := range g.Players {
		p.SpawnNext()
	}
	return nil
}

// ProcessMove applies a player action to the specified player.
func (g *Game) ProcessMove(playerID string, action Action) (linesCleared int, err error) {
	if g.State != GamePlaying {
		return 0, fmt.Errorf("game: not in playing state")
	}

	player := g.Player(playerID)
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
	player := g.Player(playerID)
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

// SendGarbage sends garbage lines from one player to a random living opponent.
func (g *Game) SendGarbage(fromID string, lines int) {
	if lines <= 0 {
		return
	}
	target := g.randomOpponent(fromID)
	if target == nil {
		return
	}
	target.Board.AddGarbageLines(lines)
	if target.Board.IsTopOut() {
		target.Alive = false
		g.checkGameOver()
	}
}

// checkGameOver ends the game once the human is out or is the last player standing.
// The winner is the highest-scoring survivor.
func (g *Game) checkGameOver() {
	if g.State != GamePlaying {
		return
	}
	var best *Player
	alive := 0
	for _, p := range g.Players {
		if !p.Alive {
			continue
		}
		alive++
		if best == nil || p.Score > best.Score {
			best = p
		}
	}
	if g.Human().Alive && alive > 1 {
		return
	}
	g.State = GameOver
	g.Winner = ""
	if best != nil {
		g.Winner = best.ID
	}
}

// Snapshot returns the full game state for SSE streaming.
func (g *Game) Snapshot() GameTickPayload {
	players := make([]PlayerSnapshot, len(g.Players))
	for i, p := range g.Players {
		players[i] = SnapshotPlayer(p)
	}
	return GameTickPayload{
		GameID:  g.ID,
		Players: players,
		State:   g.State.String(),
		Winner:  g.Winner,
	}
}

func (g *Game) randomOpponent(id string) *Player {
	var candidates []*Player
	for _, p := range g.Players {
		if p.ID != id && p.Alive {
			candidates = append(candidates, p)
		}
	}
	if len(candidates) == 0 {
		return nil
	}
	return candidates[rand.Intn(len(candidates))]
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
