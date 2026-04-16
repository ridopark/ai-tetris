package domain

// PieceType represents one of the 7 standard Tetris tetrominoes.
type PieceType int

const (
	PieceI PieceType = iota
	PieceO
	PieceT
	PieceS
	PieceZ
	PieceJ
	PieceL
	PieceCount = 7
)

func (p PieceType) String() string {
	return [...]string{"I", "O", "T", "S", "Z", "J", "L"}[p]
}

// Piece represents an active tetromino on the board.
type Piece struct {
	Type     PieceType
	Rotation int // 0-3
	X, Y     int // top-left of bounding box on board
}

// Cells returns the 4 occupied cell positions (row, col) relative to the board.
func (p Piece) Cells() [4][2]int {
	offsets := PieceOffsets[p.Type][p.Rotation]
	var cells [4][2]int
	for i, o := range offsets {
		cells[i] = [2]int{p.Y + o[0], p.X + o[1]}
	}
	return cells
}

// SpawnPiece creates a new piece at the top-center of the board.
func SpawnPiece(t PieceType) Piece {
	p := Piece{Type: t, Rotation: 0}
	// Center horizontally: I-piece is 4 wide, O is 2, rest are 3
	switch t {
	case PieceI:
		p.X = 3
		p.Y = 0
	case PieceO:
		p.X = 4
		p.Y = 0
	default:
		p.X = 3
		p.Y = 0
	}
	return p
}

// PieceOffsets defines the cell positions for each piece type and rotation.
// [pieceType][rotation][cellIndex] = {rowOffset, colOffset} from piece origin.
// Uses SRS (Super Rotation System) standard orientations.
var PieceOffsets = [PieceCount][4][4][2]int{
	// I
	{
		{{0, 0}, {0, 1}, {0, 2}, {0, 3}}, // 0: horizontal
		{{0, 2}, {1, 2}, {2, 2}, {3, 2}}, // R: vertical
		{{2, 0}, {2, 1}, {2, 2}, {2, 3}}, // 2: horizontal (shifted)
		{{0, 1}, {1, 1}, {2, 1}, {3, 1}}, // L: vertical (shifted)
	},
	// O
	{
		{{0, 0}, {0, 1}, {1, 0}, {1, 1}},
		{{0, 0}, {0, 1}, {1, 0}, {1, 1}},
		{{0, 0}, {0, 1}, {1, 0}, {1, 1}},
		{{0, 0}, {0, 1}, {1, 0}, {1, 1}},
	},
	// T
	{
		{{0, 1}, {1, 0}, {1, 1}, {1, 2}}, // 0: T pointing up
		{{0, 1}, {1, 1}, {1, 2}, {2, 1}}, // R
		{{1, 0}, {1, 1}, {1, 2}, {2, 1}}, // 2
		{{0, 1}, {1, 0}, {1, 1}, {2, 1}}, // L
	},
	// S
	{
		{{0, 1}, {0, 2}, {1, 0}, {1, 1}},
		{{0, 1}, {1, 1}, {1, 2}, {2, 2}},
		{{1, 1}, {1, 2}, {2, 0}, {2, 1}},
		{{0, 0}, {1, 0}, {1, 1}, {2, 1}},
	},
	// Z
	{
		{{0, 0}, {0, 1}, {1, 1}, {1, 2}},
		{{0, 2}, {1, 1}, {1, 2}, {2, 1}},
		{{1, 0}, {1, 1}, {2, 1}, {2, 2}},
		{{0, 1}, {1, 0}, {1, 1}, {2, 0}},
	},
	// J
	{
		{{0, 0}, {1, 0}, {1, 1}, {1, 2}},
		{{0, 1}, {0, 2}, {1, 1}, {2, 1}},
		{{1, 0}, {1, 1}, {1, 2}, {2, 2}},
		{{0, 1}, {1, 1}, {2, 0}, {2, 1}},
	},
	// L
	{
		{{0, 2}, {1, 0}, {1, 1}, {1, 2}},
		{{0, 1}, {1, 1}, {2, 1}, {2, 2}},
		{{1, 0}, {1, 1}, {1, 2}, {2, 0}},
		{{0, 0}, {0, 1}, {1, 1}, {2, 1}},
	},
}

// SRS wall kick offset data.
// WallKicksJLSTZ[fromRotation][testIndex] = {dx, dy}
// Applied when rotating: try base position, then each kick offset.
var WallKicksJLSTZ = [4][4][2]int{
	// 0->R
	{{-1, 0}, {-1, -1}, {0, 2}, {-1, 2}},
	// R->2
	{{1, 0}, {1, 1}, {0, -2}, {1, -2}},
	// 2->L
	{{1, 0}, {1, -1}, {0, 2}, {1, 2}},
	// L->0
	{{-1, 0}, {-1, 1}, {0, -2}, {-1, -2}},
}

// WallKicksI has different kick data for the I piece.
var WallKicksI = [4][4][2]int{
	// 0->R
	{{-2, 0}, {1, 0}, {-2, 1}, {1, -2}},
	// R->2
	{{-1, 0}, {2, 0}, {-1, -2}, {2, 1}},
	// 2->L
	{{2, 0}, {-1, 0}, {2, -1}, {-1, 2}},
	// L->0
	{{1, 0}, {-2, 0}, {1, 2}, {-2, -1}},
}

// WallKicksCCW for counter-clockwise rotation.
var WallKicksCCWJLSTZ = [4][4][2]int{
	// 0->L
	{{1, 0}, {1, -1}, {0, 2}, {1, 2}},
	// R->0
	{{1, 0}, {1, 1}, {0, -2}, {1, -2}},
	// 2->R
	{{-1, 0}, {-1, -1}, {0, 2}, {-1, 2}},
	// L->2
	{{-1, 0}, {-1, 1}, {0, -2}, {-1, -2}},
}

var WallKicksCCWI = [4][4][2]int{
	// 0->L
	{{-1, 0}, {2, 0}, {-1, -2}, {2, 1}},
	// R->0
	{{2, 0}, {-1, 0}, {2, -1}, {-1, 2}},
	// 2->R
	{{1, 0}, {-2, 0}, {1, 2}, {-2, -1}},
	// L->2
	{{-2, 0}, {1, 0}, {-2, 1}, {1, -2}},
}
