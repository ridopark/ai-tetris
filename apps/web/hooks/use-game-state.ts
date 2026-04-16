"use client";

import { useEffect, useRef, useState } from "react";
import type { GameTickPayload } from "@/lib/types";
import { API_URL } from "@/lib/api";
import { initAudio, playSound, startMusic, stopMusic } from "@/lib/audio";

export function useGameState(gameId: string | null) {
  const [state, setState] = useState<GameTickPayload | null>(null);
  const eventSourceRef = useRef<EventSource | null>(null);
  const prevStateRef = useRef<GameTickPayload | null>(null);
  const musicStartedRef = useRef(false);

  useEffect(() => {
    if (!gameId) return;

    const es = new EventSource(`${API_URL}/api/events?gameId=${gameId}`);
    eventSourceRef.current = es;

    es.addEventListener("GameTick", (e) => {
      const data = JSON.parse(e.data) as GameTickPayload;
      const prev = prevStateRef.current;

      // Detect events for sound
      if (prev) {
        // Line clears by human
        const humanLinesDiff = data.human.linesCleared - prev.human.linesCleared;
        if (humanLinesDiff >= 4) {
          playSound("tetris");
        } else if (humanLinesDiff > 0) {
          playSound("lineClear");
        }

        // Garbage received by human (AI cleared lines)
        const aiLinesDiff = data.ai.linesCleared - prev.ai.linesCleared;
        if (aiLinesDiff >= 2) {
          playSound("garbage");
        }

        // Level up
        if (data.human.level > prev.human.level) {
          playSound("levelUp");
        }
      }

      // Start music on first tick (only if audio was already unlocked
      // by a user gesture on the landing or game page)
      if (!musicStartedRef.current) {
        console.log("[audio] First GameTick received, starting music...");
        initAudio(); // resume if suspended
        startMusic(140);
        musicStartedRef.current = true;
      }

      prevStateRef.current = data;
      setState(data);
    });

    es.addEventListener("GameOver", (e) => {
      const data = JSON.parse(e.data) as GameTickPayload;
      setState(data);
      stopMusic();
      playSound("gameOver");
    });

    es.onerror = () => {
      // EventSource will auto-reconnect
    };

    return () => {
      es.close();
      eventSourceRef.current = null;
      stopMusic();
      musicStartedRef.current = false;
    };
  }, [gameId]);

  return state;
}
