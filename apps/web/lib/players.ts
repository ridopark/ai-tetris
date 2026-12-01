const LABELS: Record<string, string> = {
  human: "You",
  haiku: "Haiku",
  sonnet: "Sonnet",
  heuristic: "Heuristic",
};

export function playerLabel(id: string): string {
  return LABELS[id] ?? id;
}

// Must match the model IDs in backend/internal/adapters/ai/hybrid.go.
const MODELS: Record<string, string> = {
  haiku: "claude-haiku-4-5-20251001",
  sonnet: "claude-sonnet-5-5",
};

export function playerModel(id: string): string | undefined {
  return MODELS[id];
}
