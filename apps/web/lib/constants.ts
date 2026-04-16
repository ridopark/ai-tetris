export const BOARD_WIDTH = 10;
export const BOARD_HEIGHT = 20;
export const CELL_SIZE = 28;

// TETR.IO-inspired neon piece colors
// Index matches piece type + 1 (0 = empty, 8 = garbage)
export const PIECE_COLORS: Record<number, string> = {
  0: "transparent",
  1: "#31d2f7", // I - cyan
  2: "#f7d631", // O - yellow
  3: "#b451f7", // T - purple
  4: "#51f74b", // S - green
  5: "#f74b4b", // Z - red
  6: "#517bf7", // J - blue
  7: "#f7931e", // L - orange
  8: "#5a5a5a", // garbage - dark gray
};

// Glow colors (lighter/more saturated versions for box-shadow)
export const PIECE_GLOW: Record<number, string> = {
  1: "rgba(49,210,247,0.6)",
  2: "rgba(247,214,49,0.6)",
  3: "rgba(180,81,247,0.6)",
  4: "rgba(81,247,75,0.6)",
  5: "rgba(247,75,75,0.6)",
  6: "rgba(81,123,247,0.6)",
  7: "rgba(247,147,30,0.6)",
  8: "rgba(90,90,90,0.3)",
};

export const PIECE_NAMES = ["I", "O", "T", "S", "Z", "J", "L"];

export const KEY_BINDINGS: Record<string, string> = {
  ArrowLeft: "left",
  ArrowRight: "right",
  ArrowUp: "rotateCW",
  ArrowDown: "softDrop",
  " ": "hardDrop",
  z: "rotateCCW",
  Z: "rotateCCW",
  c: "hold",
  C: "hold",
};
