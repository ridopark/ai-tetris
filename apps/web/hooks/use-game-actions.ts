"use client";

import { API_URL } from "@/lib/api";
import type { CreateGameResponse } from "@/lib/types";

export async function createAndStartGame(difficulty = 5): Promise<string> {
  const createRes = await fetch(`${API_URL}/api/game/new`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ difficulty }),
  });
  const { gameId } = (await createRes.json()) as CreateGameResponse;

  await fetch(`${API_URL}/api/game/${gameId}/start`, { method: "POST" });

  return gameId;
}
