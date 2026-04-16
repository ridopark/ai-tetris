## Rules
- Read before writing. Don't re-read unchanged files.
- Edit, don't rewrite. Minimal diffs.
- No sycophantic openers ("Sure!", "Great question!") or closing fluff.
- No restating the question. No unsolicited suggestions.
- ASCII only: no em dashes, smart quotes, or Unicode decoration.
- Plain text over tables/headers unless structure aids clarity.
- No comments in code unless the WHY is non-obvious.
- No speculative abstractions, error handling for impossible cases, or backwards-compat shims.
- Parallelize independent tool calls in one message.
- User instructions override this file.

## Architecture
- Go backend: hexagonal architecture (domain -> ports -> adapters)
- Next.js 15 frontend: pure renderer, no game logic
- Communication: REST (human input) + SSE (state streaming)
- No database: in-memory game state only

## Build & Run
- Backend: `cd backend && go build -o bin/tetris-server ./cmd/tetris-server`
- Frontend: `cd apps/web && npm run dev`
- Tests: `cd backend && go test ./...`
- Docker: `docker compose -f deployments/docker-compose.yml up --build`
