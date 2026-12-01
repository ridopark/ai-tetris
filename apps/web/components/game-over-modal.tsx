"use client";

import { playerLabel } from "@/lib/players";
import type { GameTickPayload } from "@/lib/types";

interface GameOverModalProps {
  state: GameTickPayload;
  onPlayAgain: () => void;
}

export function GameOverModal({ state, onPlayAgain }: GameOverModalProps) {
  const isHumanWin = state.winner === "human";
  const isAIWin = !!state.winner && !isHumanWin;

  const winnerText = isHumanWin
    ? "YOU WIN"
    : isAIWin
      ? `${playerLabel(state.winner!).toUpperCase()} WINS`
      : "DRAW";
  const glowColor = isHumanWin
    ? "rgba(81,247,75,0.4)"
    : isAIWin
      ? "rgba(247,75,75,0.4)"
      : "rgba(247,214,49,0.4)";

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/80 backdrop-blur-sm">
      <div
        className="rounded-xl bg-gray-950 border border-gray-800 p-10 text-center max-w-2xl"
        style={{ boxShadow: `0 0 60px ${glowColor}` }}
      >
        <h2
          className="text-5xl font-bold mb-8 tracking-wider"
          style={{
            color: isHumanWin ? "#51f74b" : isAIWin ? "#f74b4b" : "#f7d631",
            textShadow: `0 0 20px ${glowColor}`,
          }}
        >
          {winnerText}
        </h2>
        <div
          className={`grid gap-8 mb-10 grid-cols-2 ${state.players.length > 2 ? "sm:grid-cols-4" : ""}`}
        >
          {state.players.map((player) => (
            <StatColumn
              key={player.id}
              label={playerLabel(player.id)}
              score={player.score}
              lines={player.linesCleared}
              level={player.level}
              pieces={player.piecesPlaced}
            />
          ))}
        </div>
        <button
          onClick={onPlayAgain}
          className="rounded-lg bg-indigo-600 px-10 py-3 text-lg font-semibold text-white hover:bg-indigo-500 transition-all hover:shadow-[0_0_20px_rgba(99,102,241,0.4)]"
        >
          Play Again
        </button>
      </div>
    </div>
  );
}

function StatColumn({
  label,
  score,
  lines,
  level,
  pieces,
}: {
  label: string;
  score: number;
  lines: number;
  level: number;
  pieces: number;
}) {
  return (
    <div>
      <div className="text-xs text-gray-500 uppercase tracking-wider mb-3 font-semibold">
        {label}
      </div>
      <div className="space-y-1 text-sm">
        <div className="text-gray-300">
          <span className="text-gray-600">Score </span>
          {score.toLocaleString()}
        </div>
        <div className="text-gray-300">
          <span className="text-gray-600">Lines </span>
          {lines}
        </div>
        <div className="text-gray-300">
          <span className="text-gray-600">Level </span>
          {level}
        </div>
        <div className="text-gray-300">
          <span className="text-gray-600">Pieces </span>
          {pieces}
        </div>
      </div>
    </div>
  );
}
