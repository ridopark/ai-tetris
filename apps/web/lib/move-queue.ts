// Throttled move sender -- prevents mobile browser freezing from rapid taps.
// Only one request in flight at a time. Drops intermediate moves.

import { API_URL } from "./api";

let inflight = false;
let lastSent = 0;
let lastAction = "";
const MIN_INTERVAL = 80; // ms between requests
const HARD_DROP_COOLDOWN = 300; // ms -- prevent double hard drops

export function queueMove(gameId: string, action: string) {
  const now = Date.now();

  // Prevent double hard drops from touch + mouse events
  if (action === "hardDrop" && lastAction === "hardDrop" && now - lastSent < HARD_DROP_COOLDOWN) {
    return;
  }

  // Throttle all moves
  if (now - lastSent < MIN_INTERVAL) {
    return;
  }

  if (inflight) return;

  lastAction = action;
  lastSent = now;
  inflight = true;

  fetch(`${API_URL}/api/game/${gameId}/move`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ action }),
    keepalive: true,
  })
    .catch(() => {})
    .finally(() => {
      inflight = false;
    });
}
