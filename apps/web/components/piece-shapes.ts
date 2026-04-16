// Compact 4x2 preview shapes for each piece type (rotation 0)
// [row, col] offsets within a 4x2 bounding box
export const PIECE_SHAPES: [number, number][][] = [
  // I
  [[1, 0], [1, 1], [1, 2], [1, 3]],
  // O
  [[0, 1], [0, 2], [1, 1], [1, 2]],
  // T
  [[0, 1], [1, 0], [1, 1], [1, 2]],
  // S
  [[0, 1], [0, 2], [1, 0], [1, 1]],
  // Z
  [[0, 0], [0, 1], [1, 1], [1, 2]],
  // J
  [[0, 0], [1, 0], [1, 1], [1, 2]],
  // L
  [[0, 2], [1, 0], [1, 1], [1, 2]],
];
