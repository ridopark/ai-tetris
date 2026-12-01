package domain

import "time"

type EventType = string

const (
	EventGameCreated  EventType = "GameCreated"
	EventGameStarted  EventType = "GameStarted"
	EventGameTick     EventType = "GameTick"
	EventPieceLocked  EventType = "PieceLocked"
	EventLinesCleared EventType = "LinesCleared"
	EventGarbageSent  EventType = "GarbageSent"
	EventGameOver     EventType = "GameOver"
)

type Event struct {
	Type       EventType   `json:"type"`
	GameID     string      `json:"gameId"`
	OccurredAt time.Time   `json:"occurredAt"`
	Payload    interface{} `json:"payload"`
}

// GameTickPayload is the primary SSE payload -- full snapshot of every board, human first.
type GameTickPayload struct {
	GameID     string           `json:"gameId"`
	Players    []PlayerSnapshot `json:"players"`
	State      string           `json:"state"`
	Winner     string           `json:"winner,omitempty"`
	Difficulty int              `json:"difficulty"`
}

type PlayerSnapshot struct {
	ID           string                       `json:"id"`
	Board        [BoardHeight][BoardWidth]int `json:"board"`
	Current      *PieceState                  `json:"current,omitempty"`
	GhostY       int                          `json:"ghostY"`
	NextQueue    []int                        `json:"nextQueue"`
	Hold         *int                         `json:"hold,omitempty"`
	Score        int                          `json:"score"`
	Level        int                          `json:"level"`
	LinesCleared int                          `json:"linesCleared"`
	PiecesPlaced int                          `json:"piecesPlaced"`
	Alive        bool                         `json:"alive"`
}

type PieceState struct {
	Type     int       `json:"type"`
	Rotation int       `json:"rotation"`
	X        int       `json:"x"`
	Y        int       `json:"y"`
	Cells    [4][2]int `json:"cells"`
}

// SnapshotPlayer creates a PlayerSnapshot from a Player.
func SnapshotPlayer(p *Player) PlayerSnapshot {
	nextQueue := make([]int, len(p.NextQueue))
	for i, t := range p.NextQueue {
		nextQueue[i] = int(t)
	}
	snap := PlayerSnapshot{
		ID:           p.ID,
		Board:        p.Board.Cells,
		NextQueue:    nextQueue,
		Score:        p.Score,
		Level:        p.Level,
		LinesCleared: p.LinesCleared,
		PiecesPlaced: p.PiecesPlaced,
		Alive:        p.Alive,
	}
	if p.Hold != nil {
		h := int(*p.Hold)
		snap.Hold = &h
	}
	if p.Current != nil {
		cells := p.Current.Cells()
		snap.Current = &PieceState{
			Type:     int(p.Current.Type),
			Rotation: p.Current.Rotation,
			X:        p.Current.X,
			Y:        p.Current.Y,
			Cells:    cells,
		}
		snap.GhostY = ghostY(&p.Board, p.Current)
	}
	return snap
}

// ghostY calculates the Y position where the piece would land if hard-dropped.
func ghostY(b *Board, p *Piece) int {
	ghost := *p
	for {
		ghost.Y++
		if !b.IsValid(ghost) {
			return ghost.Y - 1
		}
	}
}
