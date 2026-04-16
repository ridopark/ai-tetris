// Throttled move sender -- batches rapid inputs and sends at most
// one request per 50ms to prevent mobile browser freezing.

import { API_URL } from "./api";

let pending: string | null = null;
let inflight = false;
const MIN_INTERVAL = 50; // ms between requests
let lastSent = 0;

export function queueMove(gameId: string, action: string) {
  pending = action;
  flush(gameId);
}

function flush(gameId: string) {
  if (inflight || !pending) return;

  const now = Date.now();
  const wait = MIN_INTERVAL - (now - lastSent);

  if (wait > 0) {
    setTimeout(() => flush(gameId), wait);
    return;
  }

  const action = pending;
  pending = null;
  inflight = true;
  lastSent = Date.now();

  // Fire-and-forget with keepalive so the browser doesn't block on it
  fetch(`${API_URL}/api/game/${gameId}/move`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ action }),
    keepalive: true,
  })
    .catch(() => {})
    .finally(() => {
      inflight = false;
      if (pending) flush(gameId);
    });
}
