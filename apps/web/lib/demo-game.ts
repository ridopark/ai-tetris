// Self-playing board for the landing page preview. Decorative only: real games
// are simulated by the backend.

import { BOARD_HEIGHT, BOARD_WIDTH } from "./constants";
import type { PlayerSnapshot } from "./types";

type Cell = [number, number];

interface DemoPiece {
  type: number;
  rotation: number;
  x: number;
  y: number;
}

export interface DemoState {
  board: number[][];
  piece: DemoPiece | null;
  targetX: number;
  score: number;
  lines: number;
}

// Piece order matches PIECE_COLORS: I, O, T, S, Z, J, L.
const BASE_SHAPES: Cell[][] = [
  [[1, 0], [1, 1], [1, 2], [1, 3]],
  [[0, 0], [0, 1], [1, 0], [1, 1]],
  [[0, 1], [1, 0], [1, 1], [1, 2]],
  [[0, 1], [0, 2], [1, 0], [1, 1]],
  [[0, 0], [0, 1], [1, 1], [1, 2]],
  [[0, 0], [1, 0], [1, 1], [1, 2]],
  [[0, 2], [1, 0], [1, 1], [1, 2]],
];
const BOX_SIZES = [4, 2, 3, 3, 3, 3, 3];
const SPAWN_X = 3;
const LINE_SCORES = [0, 100, 300, 500, 800];

function cellsOf(piece: DemoPiece): Cell[] {
  const size = BOX_SIZES[piece.type];
  let cells = BASE_SHAPES[piece.type];
  for (let i = 0; i < piece.rotation; i++) {
    cells = cells.map(([r, c]) => [c, size - 1 - r]);
  }
  return cells.map(([r, c]) => [r + piece.y, c + piece.x]);
}

function fits(board: number[][], piece: DemoPiece): boolean {
  return cellsOf(piece).every(
    ([r, c]) => c >= 0 && c < BOARD_WIDTH && r < BOARD_HEIGHT && (r < 0 || board[r][c] === 0)
  );
}

function landingY(board: number[][], piece: DemoPiece): number {
  let y = piece.y;
  while (fits(board, { ...piece, y: y + 1 })) y++;
  return y;
}

function lock(board: number[][], piece: DemoPiece): { board: number[][]; cleared: number } {
  const next = board.map((row) => [...row]);
  for (const [r, c] of cellsOf(piece)) {
    if (r >= 0) next[r][c] = piece.type + 1;
  }
  const kept = next.filter((row) => row.some((cell) => cell === 0));
  const cleared = BOARD_HEIGHT - kept.length;
  const empty = Array.from({ length: cleared }, () => Array<number>(BOARD_WIDTH).fill(0));
  return { board: [...empty, ...kept], cleared };
}

// Lower is better: penalizes height, holes and an uneven surface, rewards clears.
function cost(board: number[][], cleared: number): number {
  let height = 0;
  let holes = 0;
  let bumpiness = 0;
  let previous = -1;
  for (let c = 0; c < BOARD_WIDTH; c++) {
    let top = BOARD_HEIGHT;
    for (let r = 0; r < BOARD_HEIGHT; r++) {
      if (board[r][c] !== 0) {
        top = Math.min(top, r);
      } else if (r > top) {
        holes++;
      }
    }
    const columnHeight = BOARD_HEIGHT - top;
    height += columnHeight;
    if (previous >= 0) bumpiness += Math.abs(columnHeight - previous);
    previous = columnHeight;
  }
  return 0.51 * height + 0.36 * holes + 0.18 * bumpiness - 0.76 * cleared;
}

function emptyBoard(): number[][] {
  return Array.from({ length: BOARD_HEIGHT }, () => Array<number>(BOARD_WIDTH).fill(0));
}

export function initialDemoState(): DemoState {
  return { board: emptyBoard(), piece: null, targetX: SPAWN_X, score: 0, lines: 0 };
}

function spawn(state: DemoState): DemoState {
  const type = Math.floor(Math.random() * BASE_SHAPES.length);
  let best: { rotation: number; x: number; cost: number } | null = null;
  for (let rotation = 0; rotation < 4; rotation++) {
    for (let x = -2; x < BOARD_WIDTH; x++) {
      const candidate = { type, rotation, x, y: 0 };
      if (!fits(state.board, candidate)) continue;
      const result = lock(state.board, { ...candidate, y: landingY(state.board, candidate) });
      const candidateCost = cost(result.board, result.cleared);
      if (!best || candidateCost < best.cost) best = { rotation, x, cost: candidateCost };
    }
  }
  const piece = { type, rotation: best?.rotation ?? 0, x: SPAWN_X, y: 0 };
  // Topped out: start over, like a new game.
  if (!best || !fits(state.board, piece)) return initialDemoState();
  return { ...state, piece, targetX: best.x };
}

/** Advances the demo by one frame: slide toward the chosen column, then fall and lock. */
export function stepDemo(state: DemoState): DemoState {
  const { piece, board } = state;
  if (!piece) return spawn(state);

  if (piece.x !== state.targetX) {
    const moved = { ...piece, x: piece.x + Math.sign(state.targetX - piece.x) };
    if (fits(board, moved)) return { ...state, piece: moved };
  }

  const fallen = { ...piece, y: piece.y + 1 };
  if (fits(board, fallen)) return { ...state, piece: fallen };

  const result = lock(board, piece);
  return {
    ...state,
    board: result.board,
    piece: null,
    score: state.score + LINE_SCORES[result.cleared],
    lines: state.lines + result.cleared,
  };
}

export function demoSnapshot(state: DemoState, id: string): PlayerSnapshot {
  const { piece } = state;
  return {
    id,
    board: state.board,
    current: piece && { ...piece, cells: cellsOf(piece) },
    ghostY: piece ? landingY(state.board, piece) : 0,
    nextQueue: [],
    hold: null,
    score: state.score,
    level: 0,
    linesCleared: state.lines,
    piecesPlaced: 0,
    alive: true,
  };
}
