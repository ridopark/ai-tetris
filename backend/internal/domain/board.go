package domain

import "math/rand"

const (
	BoardWidth  = 10
	BoardHeight = 20
)

// Board represents a 10x20 Tetris playing field.
// Cell values: 0 = empty, 1-7 = piece type color (PieceI+1 through PieceL+1), 8 = garbage.
type Board struct {
	Cells [BoardHeight][BoardWidth]int
}

// IsValid returns true if the piece fits on the board without collision.
func (b *Board) IsValid(p Piece) bool {
	for _, c := range p.Cells() {
		row, col := c[0], c[1]
		if row < 0 || row >= BoardHeight || col < 0 || col >= BoardWidth {
			return false
		}
		if b.Cells[row][col] != 0 {
			return false
		}
	}
	return true
}

// Lock freezes the piece onto the board.
func (b *Board) Lock(p Piece) {
	color := int(p.Type) + 1
	for _, c := range p.Cells() {
		row, col := c[0], c[1]
		if row >= 0 && row < BoardHeight && col >= 0 && col < BoardWidth {
			b.Cells[row][col] = color
		}
	}
}

// ClearLines removes completed lines and returns how many were cleared.
func (b *Board) ClearLines() int {
	cleared := 0
	writeRow := BoardHeight - 1
	for readRow := BoardHeight - 1; readRow >= 0; readRow-- {
		if b.isLineFull(readRow) {
			cleared++
			continue
		}
		if writeRow != readRow {
			b.Cells[writeRow] = b.Cells[readRow]
		}
		writeRow--
	}
	// Clear remaining top rows
	for ; writeRow >= 0; writeRow-- {
		b.Cells[writeRow] = [BoardWidth]int{}
	}
	return cleared
}

func (b *Board) isLineFull(row int) bool {
	for col := 0; col < BoardWidth; col++ {
		if b.Cells[row][col] == 0 {
			return false
		}
	}
	return true
}

// AddGarbageLines pushes existing rows up and inserts garbage rows at the bottom.
// Each garbage row is filled with color 8 except for a single random gap.
func (b *Board) AddGarbageLines(count int) {
	if count <= 0 {
		return
	}
	// Shift existing rows up
	for row := 0; row < BoardHeight-count; row++ {
		b.Cells[row] = b.Cells[row+count]
	}
	// Insert garbage at bottom
	for row := BoardHeight - count; row < BoardHeight; row++ {
		gapCol := rand.Intn(BoardWidth)
		for col := 0; col < BoardWidth; col++ {
			if col == gapCol {
				b.Cells[row][col] = 0
			} else {
				b.Cells[row][col] = 8 // garbage color
			}
		}
	}
}

// IsTopOut checks if any cell in the top 2 rows is occupied (game over condition).
func (b *Board) IsTopOut() bool {
	for row := 0; row < 2; row++ {
		for col := 0; col < BoardWidth; col++ {
			if b.Cells[row][col] != 0 {
				return true
			}
		}
	}
	return false
}

// ColumnHeight returns the height of the tallest occupied cell in a column.
func (b *Board) ColumnHeight(col int) int {
	for row := 0; row < BoardHeight; row++ {
		if b.Cells[row][col] != 0 {
			return BoardHeight - row
		}
	}
	return 0
}

// AggregateHeight returns the sum of all column heights.
func (b *Board) AggregateHeight() int {
	total := 0
	for col := 0; col < BoardWidth; col++ {
		total += b.ColumnHeight(col)
	}
	return total
}

// Holes returns the number of empty cells that have a filled cell above them.
func (b *Board) Holes() int {
	holes := 0
	for col := 0; col < BoardWidth; col++ {
		foundBlock := false
		for row := 0; row < BoardHeight; row++ {
			if b.Cells[row][col] != 0 {
				foundBlock = true
			} else if foundBlock {
				holes++
			}
		}
	}
	return holes
}

// Bumpiness returns the sum of absolute height differences between adjacent columns.
func (b *Board) Bumpiness() int {
	bump := 0
	for col := 0; col < BoardWidth-1; col++ {
		diff := b.ColumnHeight(col) - b.ColumnHeight(col+1)
		if diff < 0 {
			diff = -diff
		}
		bump += diff
	}
	return bump
}

// CompleteLines returns the number of full lines without clearing them.
func (b *Board) CompleteLines() int {
	count := 0
	for row := 0; row < BoardHeight; row++ {
		if b.isLineFull(row) {
			count++
		}
	}
	return count
}

// Clone returns a deep copy of the board.
func (b *Board) Clone() Board {
	var clone Board
	clone.Cells = b.Cells
	return clone
}
