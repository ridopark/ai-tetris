"use client";

import { useEffect } from "react";
import { KEY_BINDINGS } from "@/lib/constants";
import { initAudio, playSound } from "@/lib/audio";
import { queueMove } from "@/lib/move-queue";

export function usePlayerInput(gameId: string | null) {
  useEffect(() => {
    if (!gameId) return;

    const handler = (e: KeyboardEvent) => {
      const action = KEY_BINDINGS[e.key];
      if (action) {
        e.preventDefault();
        initAudio();
        playSound(action);
        queueMove(gameId, action);
      }
    };

    window.addEventListener("keydown", handler);
    return () => window.removeEventListener("keydown", handler);
  }, [gameId]);
}
