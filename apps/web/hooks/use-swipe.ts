"use client";

import { useEffect, useRef } from "react";
import { API_URL } from "@/lib/api";
import { playSound } from "@/lib/audio";

const SWIPE_THRESHOLD = 30;

export function useSwipe(gameId: string | null) {
  const touchStart = useRef<{ x: number; y: number } | null>(null);

  useEffect(() => {
    if (!gameId) return;

    function handleTouchStart(e: TouchEvent) {
      const touch = e.touches[0];
      touchStart.current = { x: touch.clientX, y: touch.clientY };
    }

    function handleTouchEnd(e: TouchEvent) {
      if (!touchStart.current) return;
      const touch = e.changedTouches[0];
      const dx = touch.clientX - touchStart.current.x;
      const dy = touch.clientY - touchStart.current.y;
      touchStart.current = null;

      const absDx = Math.abs(dx);
      const absDy = Math.abs(dy);

      // Only trigger swipe if it exceeds threshold and the target isn't a button
      const target = e.target as HTMLElement;
      if (target.closest("button")) return;

      if (absDx < SWIPE_THRESHOLD && absDy < SWIPE_THRESHOLD) return;

      let action: string | null = null;
      if (absDy > absDx) {
        // Vertical swipe
        if (dy < -SWIPE_THRESHOLD) {
          action = "hardDrop";
        } else if (dy > SWIPE_THRESHOLD) {
          action = "softDrop";
        }
      } else {
        // Horizontal swipe
        if (dx < -SWIPE_THRESHOLD) {
          action = "left";
        } else if (dx > SWIPE_THRESHOLD) {
          action = "right";
        }
      }

      if (action) {
        playSound(action);
        fetch(`${API_URL}/api/game/${gameId}/move`, {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ action }),
        });
      }
    }

    document.addEventListener("touchstart", handleTouchStart, { passive: true });
    document.addEventListener("touchend", handleTouchEnd, { passive: true });
    return () => {
      document.removeEventListener("touchstart", handleTouchStart);
      document.removeEventListener("touchend", handleTouchEnd);
    };
  }, [gameId]);
}
