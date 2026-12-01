export interface PieceState {
  type: number;
  rotation: number;
  x: number;
  y: number;
  cells: [number, number][];
}

export interface PlayerSnapshot {
  id: string;
  board: number[][];
  current: PieceState | null;
  ghostY: number;
  nextQueue: number[];
  hold: number | null;
  score: number;
  level: number;
  linesCleared: number;
  piecesPlaced: number;
  alive: boolean;
}

export interface GameTickPayload {
  gameId: string;
  /** Human first, then the AI opponents. */
  players: PlayerSnapshot[];
  state: "waiting" | "playing" | "over";
  winner?: string;
  difficulty: number;
}

export interface CreateGameResponse {
  gameId: string;
}

// Sound event types for the audio system
export type SoundEvent =
  | "move"
  | "rotate"
  | "softDrop"
  | "hardDrop"
  | "lock"
  | "lineClear"
  | "tetris"
  | "garbage"
  | "hold"
  | "gameOver"
  | "levelUp";
