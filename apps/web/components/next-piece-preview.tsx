"use client";

import { PIECE_COLORS, PIECE_GLOW } from "@/lib/constants";
import { PIECE_SHAPES } from "./piece-shapes";

interface NextPiecePreviewProps {
  pieceType: number;
  label?: string;
  size?: number;
}

export function NextPiecePreview({ pieceType, label, size = 18 }: NextPiecePreviewProps) {
  const shape = PIECE_SHAPES[pieceType] || [];
  const color = PIECE_COLORS[pieceType + 1] || "#666";
  const glow = PIECE_GLOW[pieceType + 1];

  return (
    <div>
      {label && (
        <div className="text-[10px] text-gray-600 uppercase tracking-wider mb-1">{label}</div>
      )}
      <div className="flex items-center justify-center" style={{ minHeight: size * 2 + 4 }}>
        <div
          style={{
            display: "grid",
            gridTemplateColumns: `repeat(4, ${size}px)`,
            gridTemplateRows: `repeat(2, ${size}px)`,
            gap: "1px",
          }}
        >
          {Array.from({ length: 8 }).map((_, i) => {
            const row = Math.floor(i / 4);
            const col = i % 4;
            const filled = shape.some(([r, c]: [number, number]) => r === row && c === col);
            return (
              <div
                key={i}
                style={{
                  backgroundColor: filled ? color : "transparent",
                  borderRadius: "2px",
                  boxShadow: filled && glow ? `0 0 6px ${glow}` : "none",
                  border: filled ? "1px solid rgba(255,255,255,0.1)" : "none",
                }}
              />
            );
          })}
        </div>
      </div>
    </div>
  );
}
