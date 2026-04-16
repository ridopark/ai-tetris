"use client";

import { NextPiecePreview } from "./next-piece-preview";

interface NextQueueProps {
  queue: number[];
}

export function NextQueue({ queue }: NextQueueProps) {
  return (
    <div className="rounded bg-gray-900/50 border border-gray-800/50 p-3">
      <div className="text-[10px] text-gray-600 uppercase tracking-wider mb-2">Next</div>
      <div className="flex flex-col gap-2">
        {queue.map((pieceType, i) => (
          <div
            key={i}
            style={{ opacity: 1 - i * 0.12 }}
          >
            <NextPiecePreview
              pieceType={pieceType}
              size={i === 0 ? 16 : 13}
            />
          </div>
        ))}
      </div>
    </div>
  );
}
