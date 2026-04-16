"use client";

import { useCallback } from "react";
import { API_URL } from "@/lib/api";
import { initAudio, playSound } from "@/lib/audio";

interface TouchControlsProps {
  gameId: string;
}

function sendMove(gameId: string, action: string) {
  initAudio();
  playSound(action);
  fetch(`${API_URL}/api/game/${gameId}/move`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ action }),
  });
}

export function TouchControls({ gameId }: TouchControlsProps) {
  const move = useCallback(
    (action: string) => sendMove(gameId, action),
    [gameId]
  );

  return (
    <div className="flex flex-col gap-2 w-full max-w-[360px] mx-auto select-none">
      {/* Top row: rotate + hold */}
      <div className="flex justify-between">
        <ControlButton label="HOLD" icon="⟳" onPress={() => move("hold")} small />
        <div className="flex gap-2">
          <ControlButton label="↺" onPress={() => move("rotateCCW")} />
          <ControlButton label="↻" onPress={() => move("rotateCW")} />
        </div>
      </div>

      {/* Bottom row: movement + drops */}
      <div className="flex items-center justify-between gap-2">
        {/* Left side: directional */}
        <div className="flex gap-1">
          <ControlButton label="◀" onPress={() => move("left")} />
          <ControlButton label="▼" onPress={() => move("softDrop")} />
          <ControlButton label="▶" onPress={() => move("right")} />
        </div>
        {/* Right side: hard drop */}
        <ControlButton
          label="DROP"
          onPress={() => move("hardDrop")}
          wide
          accent
        />
      </div>
    </div>
  );
}

function ControlButton({
  label,
  icon,
  onPress,
  small,
  wide,
  accent,
}: {
  label: string;
  icon?: string;
  onPress: () => void;
  small?: boolean;
  wide?: boolean;
  accent?: boolean;
}) {
  return (
    <button
      onTouchStart={(e) => {
        e.preventDefault();
        onPress();
      }}
      onMouseDown={(e) => {
        e.preventDefault();
        onPress();
      }}
      className={`
        flex items-center justify-center rounded-lg font-bold select-none
        active:scale-95 transition-transform
        ${accent
          ? "bg-indigo-600 text-white active:bg-indigo-500"
          : "bg-gray-800 text-gray-300 border border-gray-700 active:bg-gray-700"
        }
        ${small ? "px-3 py-2 text-xs" : ""}
        ${wide ? "px-6 py-4 text-sm" : ""}
        ${!small && !wide ? "w-14 h-14 text-xl" : ""}
      `}
    >
      {icon || label}
    </button>
  );
}
