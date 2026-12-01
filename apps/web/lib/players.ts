const LABELS: Record<string, string> = {
  human: "You",
  haiku: "Haiku",
  "haiku-thinking": "Haiku Think",
  heuristic: "Heuristic",
};

export function playerLabel(id: string): string {
  return LABELS[id] ?? id;
}

// Must match the models in backend/internal/adapters/ai/hybrid.go.
const MODELS: Record<string, string> = {
  haiku: "claude-haiku-5-5, no thinking",
  "haiku-thinking": "claude-haiku-5-5, thinking",
};

export function playerModel(id: string): string | undefined {
  return MODELS[id];
}
