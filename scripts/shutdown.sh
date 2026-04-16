#!/usr/bin/env bash
set -euo pipefail

echo "=== AI Tetris: Shutting down services ==="

if tmux has-session -t tetris-server 2>/dev/null; then
  tmux kill-session -t tetris-server
  echo "  tetris-server: stopped"
else
  echo "  tetris-server: not running"
fi

if tmux has-session -t tetris-web 2>/dev/null; then
  tmux kill-session -t tetris-web
  echo "  tetris-web:    stopped"
else
  echo "  tetris-web:    not running"
fi

# Kill any stragglers on ports
for port in 8082 3002; do
  pid=$(lsof -ti ":$port" 2>/dev/null || true)
  if [ -n "$pid" ]; then
    echo "  Killing straggler on port $port (PID $pid)"
    kill "$pid" 2>/dev/null || true
  fi
done

echo "Done."
