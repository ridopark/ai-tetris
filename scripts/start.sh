#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

echo "=== AI Tetris: Starting services ==="

# Source .env if it exists
if [ -f "$ROOT/.env" ]; then
  set -a
  source "$ROOT/.env"
  set +a
  echo "Loaded .env"
fi

# Kill any existing processes on our ports
for port in 8082 3002; do
  pid=$(lsof -ti ":$port" 2>/dev/null || true)
  if [ -n "$pid" ]; then
    echo "Killing process on port $port (PID $pid)"
    kill "$pid" 2>/dev/null || true
    sleep 1
  fi
done

# Build backend
echo "Building backend..."
cd backend && go build -o bin/tetris-server ./cmd/tetris-server
cd "$ROOT"

# Start backend in tmux
if tmux has-session -t tetris-server 2>/dev/null; then
  echo "Killing existing tetris-server tmux session"
  tmux kill-session -t tetris-server
fi
tmux new-session -d -s tetris-server \
  "cd $ROOT/backend && PORT=8082 ANTHROPIC_API_KEY=${ANTHROPIC_API_KEY:-} ./bin/tetris-server 2>&1 | tee $ROOT/logs/tetris-server.log"
echo "tetris-server started in tmux"

# Start frontend in tmux
if tmux has-session -t tetris-web 2>/dev/null; then
  echo "Killing existing tetris-web tmux session"
  tmux kill-session -t tetris-web
fi
tmux new-session -d -s tetris-web \
  "cd $ROOT/apps/web && PORT=3002 BACKEND_URL=http://localhost:8082 NEXT_PUBLIC_BACKEND_URL=http://localhost:8082 npm run dev 2>&1 | tee $ROOT/logs/tetris-web.log"
echo "tetris-web started in tmux"

sleep 2
echo ""
echo "=== Services ==="
tmux has-session -t tetris-server 2>/dev/null && echo "  tetris-server: running" || echo "  tetris-server: NOT running"
tmux has-session -t tetris-web 2>/dev/null && echo "  tetris-web:    running" || echo "  tetris-web:    NOT running"
echo ""
echo "Backend:  http://localhost:8082"
echo "Frontend: http://localhost:3002"
echo ""
echo "Logs: tail -f logs/tetris-server.log"
echo "      tail -f logs/tetris-web.log"
