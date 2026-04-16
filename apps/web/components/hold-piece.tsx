"use client";

import { NextPiecePreview } from "./next-piece-preview";

interface HoldPieceProps {
  pieceType: number | null;
}

export function HoldPiece({ pieceType }: HoldPieceProps) {
  return (
    <div className="rounded bg-gray-900/50 border border-gray-800/50 p-3">
      <div className="text-[10px] text-gray-600 uppercase tracking-wider mb-2">Hold</div>
      {pieceType !== null ? (
        <NextPiecePreview pieceType={pieceType} size={16} />
      ) : (
        <div className="h-[36px]" />
      )}
    </div>
  );
}
