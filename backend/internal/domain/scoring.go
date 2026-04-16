package domain

import "time"

// Action represents a player input action.
type Action int

const (
	ActionLeft Action = iota
	ActionRight
	ActionRotateCW
	ActionRotateCCW
	ActionSoftDrop
	ActionHardDrop
	ActionHold
)

var ActionNames = map[string]Action{
	"left":      ActionLeft,
	"right":     ActionRight,
	"rotateCW":  ActionRotateCW,
	"rotateCCW": ActionRotateCCW,
	"softDrop":  ActionSoftDrop,
	"hardDrop":  ActionHardDrop,
	"hold":      ActionHold,
}

// CalcScore returns the score for clearing lines at a given level.
// Standard NES-style scoring: 1=100, 2=300, 3=500, 4(tetris)=800, multiplied by (level+1).
func CalcScore(linesCleared int, level int) int {
	base := 0
	switch linesCleared {
	case 1:
		base = 100
	case 2:
		base = 300
	case 3:
		base = 500
	case 4:
		base = 800
	}
	return base * (level + 1)
}

// GarbageLines returns the number of garbage lines to send to the opponent.
func GarbageLines(linesCleared int) int {
	switch linesCleared {
	case 2:
		return 1
	case 3:
		return 2
	case 4:
		return 4
	default:
		return 0
	}
}

// TickInterval returns the gravity tick duration for a given level.
// Speeds up as level increases, minimum 50ms.
func TickInterval(level int) time.Duration {
	ms := 1000 - (level * 80)
	if ms < 50 {
		ms = 50
	}
	return time.Duration(ms) * time.Millisecond
}
