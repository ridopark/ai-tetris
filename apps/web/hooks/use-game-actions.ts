"use client";

import type { CreateGameResponse } from "@/lib/types";

export async function createAndStartGame(difficulty = 5): Promise<string> {
  const createRes = await fetch("/api/game/new", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ difficulty }),
  });
  const { gameId } = (await createRes.json()) as CreateGameResponse;

  await fetch(`/api/game/${gameId}/start`, { method: "POST" });

  return gameId;
}
