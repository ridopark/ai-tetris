"use client";

import { useEffect } from "react";
import { KEY_BINDINGS } from "@/lib/constants";
import { API_URL } from "@/lib/api";
import { initAudio, playSound } from "@/lib/audio";

export function usePlayerInput(gameId: string | null) {
  useEffect(() => {
    if (!gameId) return;

    const handler = (e: KeyboardEvent) => {
      const action = KEY_BINDINGS[e.key];
      if (action) {
        e.preventDefault();
        initAudio(); // Unlock audio on first keypress
        playSound(action);
        fetch(`${API_URL}/api/game/${gameId}/move`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ action }),
        });
      }
    };

    window.addEventListener("keydown", handler);
    return () => window.removeEventListener("keydown", handler);
  }, [gameId]);
}
