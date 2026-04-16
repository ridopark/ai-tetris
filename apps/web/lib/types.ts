export interface PieceState {
  type: number;
  rotation: number;
  x: number;
  y: number;
  cells: [number, number][];
}

export interface PlayerSnapshot {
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
  human: PlayerSnapshot;
  ai: PlayerSnapshot;
  state: "waiting" | "playing" | "over";
  winner?: string;
  aiMode: "haiku" | "heuristic";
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
