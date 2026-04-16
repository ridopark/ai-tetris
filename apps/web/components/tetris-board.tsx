"use client";

import { BOARD_HEIGHT, BOARD_WIDTH, CELL_SIZE, PIECE_COLORS, PIECE_GLOW } from "@/lib/constants";
import type { PlayerSnapshot } from "@/lib/types";

interface TetrisBoardProps {
  player: PlayerSnapshot;
  label: string;
  cellSize?: number;
}

export function TetrisBoard({ player, label, cellSize = CELL_SIZE }: TetrisBoardProps) {
  const display: number[][] = player.board.map((row) => [...row]);

  // Ghost piece overlay
  if (player.current) {
    const ghostCells = getCellsAtY(player.current, player.ghostY);
    for (const [row, col] of ghostCells) {
      if (row >= 0 && row < BOARD_HEIGHT && col >= 0 && col < BOARD_WIDTH) {
        if (display[row][col] === 0) {
          display[row][col] = -(player.current.type + 1);
        }
      }
    }
  }

  // Active piece overlay
  if (player.current) {
    for (const [row, col] of player.current.cells) {
      if (row >= 0 && row < BOARD_HEIGHT && col >= 0 && col < BOARD_WIDTH) {
        display[row][col] = player.current.type + 1;
      }
    }
  }

  const boardWidth = BOARD_WIDTH * cellSize + (BOARD_WIDTH - 1);
  const boardHeight = BOARD_HEIGHT * cellSize + (BOARD_HEIGHT - 1);

  return (
    <div className="flex flex-col items-center gap-2">
      <div className="text-xs font-bold uppercase tracking-[0.2em] text-gray-500">
        {label}
      </div>
      <div
        className="relative border-2 border-gray-800 rounded-sm"
        style={{
          width: boardWidth + 4,
          height: boardHeight + 4,
          background: "#0a0a0f",
          boxShadow: "0 0 30px rgba(0,0,0,0.8), inset 0 0 20px rgba(0,0,0,0.5)",
        }}
      >
        <div
          style={{
            display: "grid",
            gridTemplateColumns: `repeat(${BOARD_WIDTH}, ${cellSize}px)`,
            gridTemplateRows: `repeat(${BOARD_HEIGHT}, ${cellSize}px)`,
            gap: "1px",
          }}
        >
          {display.flatMap((row, r) =>
            row.map((cell, c) => {
              const isGhost = cell < 0;
              const colorIdx = Math.abs(cell);
              const color = PIECE_COLORS[colorIdx] || "transparent";
              const glow = PIECE_GLOW[colorIdx];
              const isEmpty = cell === 0;

              return (
                <div
                  key={`${r}-${c}`}
                  style={{
                    background: isEmpty
                      ? (r + c) % 2 === 0 ? "#0e0e18" : "#0c0c15"
                      : color,
                    opacity: isGhost ? 0.3 : 1,
                    borderRadius: "2px",
                    boxShadow:
                      !isEmpty && !isGhost && glow
                        ? `0 0 8px ${glow}, inset 0 0 4px rgba(255,255,255,0.15)`
                        : isEmpty
                          ? "inset 0 0 1px rgba(255,255,255,0.03)"
                          : "none",
                    border: isGhost
                      ? `2px solid ${color}`
                      : !isEmpty
                        ? `1px solid ${color}`
                        : "none",
                  }}
                />
              );
            })
          )}
        </div>
        {/* Board border glow */}
        {!player.alive && (
          <div
            className="absolute inset-0 rounded-sm pointer-events-none"
            style={{
              boxShadow: "inset 0 0 40px rgba(247,75,75,0.3)",
            }}
          />
        )}
      </div>
    </div>
  );
}

function getCellsAtY(
  piece: { type: number; rotation: number; x: number; y: number; cells: [number, number][] },
  targetY: number
): [number, number][] {
  const dy = targetY - piece.y;
  return piece.cells.map(([row, col]) => [row + dy, col] as [number, number]);
}
