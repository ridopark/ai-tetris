"use client";

import type { PlayerSnapshot } from "@/lib/types";

interface ScorePanelProps {
  player: PlayerSnapshot;
}

export function ScorePanel({ player }: ScorePanelProps) {
  return (
    <div className="flex flex-col gap-2 min-w-[90px]">
      <StatBlock label="Score" value={player.score.toLocaleString()} />
      <StatBlock label="Level" value={player.level.toString()} />
      <StatBlock label="Lines" value={player.linesCleared.toString()} />
    </div>
  );
}

function StatBlock({ label, value }: { label: string; value: string }) {
  return (
    <div className="rounded bg-gray-900/50 border border-gray-800/50 px-3 py-2">
      <div className="text-[10px] text-gray-600 uppercase tracking-wider">{label}</div>
      <div className="text-base font-mono font-bold text-gray-200">{value}</div>
    </div>
  );
}
