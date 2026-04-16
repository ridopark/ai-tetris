# AI Tetris: Human vs AI Side-by-Side

## Context

Build a competitive two-player Tetris web game where a human plays on the left board and an AI opponent plays on the right board, both in real-time. The project follows the same Go + Next.js hexagonal architecture patterns as `/home/ridopark/src/oh-my-opentrade`, reusing its `.claude/agents`, Makefile conventions, Docker patterns, and SSE-based real-time communication.

## Architecture

- **Backend (Go)**: Server-authoritative game engine. Manages state for both players, processes human input via REST, runs AI as a goroutine, streams state via SSE.
- **Frontend (Next.js 15)**: Pure renderer. Receives board state via SSE, sends keyboard input via REST POST. No client-side game logic.
- **No database**: Games are in-memory only. No persistence needed.

## Directory Structure

```
ai-tetris/
  CLAUDE.md
  Makefile
  .claude/
    settings.json
    agents/
      go-architect.md        (adapted from omo)
      frontend-dev.md         (adapted from omo dashboard-dev)
      code-reviewer.md        (copied from omo)
      implementation-plan.md  (copied from omo)
      qa-inspector.md         (adapted from omo)
      tdd-red.md              (copied from omo)
      tdd-green.md            (copied from omo)
      tdd-refactor.md         (copied from omo)
      code-fixer.md           (copied from omo)
      post-commit-reviewer.md (copied from omo)
  backend/
    go.mod
    cmd/tetris-server/main.go
    internal/
      config/config.go
      logger/logger.go
      domain/
        piece.go              (7 tetrominoes, SRS rotation, wall kicks)
        board.go              (10x20 grid, collision, line clearing, garbage)
        game.go               (aggregate root: two players, state machine)
        player.go             (board + score + bag + hold piece)
        event.go              (GameTick, GameOver, LinesCleared events)
        scoring.go            (score calc, level speed curve, garbage rules)
      ports/
        game_engine.go
        ai_player.go
        event_bus.go
      app/
        game_service.go       (session management, tick loops, AI goroutine)
      adapters/
        eventbus/memory/bus.go
        http/handler.go       (REST: /api/game/new, /move, /state)
        http/middleware.go
        sse/handler.go        (SSE: /api/events)
        ai/llm.go             (primary: Claude Haiku 4.5 via Anthropic API)
        ai/heuristic.go       (fallback: weighted heuristic evaluation)
        ai/hybrid.go          (orchestrator: LLM primary, heuristic fallback)
  apps/
    web/
      package.json
      next.config.ts          (standalone output, API rewrites to Go backend)
      app/
        layout.tsx
        page.tsx              (start screen)
        globals.css
        game/page.tsx         (side-by-side boards)
      components/
        tetris-board.tsx      (CSS grid, ghost piece)
        next-piece-preview.tsx
        score-panel.tsx
        game-over-modal.tsx
        hold-piece.tsx
      hooks/
        use-game-state.ts     (SSE subscription)
        use-player-input.ts   (keyboard -> REST POST)
        use-game-actions.ts   (create/start game)
      lib/
        types.ts
        constants.ts
        event-stream.ts
        utils.ts
  deployments/
    Dockerfile              (Go multi-stage, distroless)
    Dockerfile.web          (Next.js standalone)
    docker-compose.yml      (tetris-server + web)
    Caddyfile
```

## Implementation Phases

### Phase 1: Project Scaffolding
- `git init`, create `go.mod` (github.com/ridopark/ai-tetris/backend, Go 1.25)
- Create Next.js 15 app at `apps/web/` (React 19, Tailwind CSS 4, shadcn/ui)
- Copy and adapt agents from omo `.claude/agents/`
- Create `Makefile` (build, test, lint, dev-backend, dev-frontend, docker-up)
- Create `CLAUDE.md` with project rules
- Create `deployments/` (Dockerfile, Dockerfile.web, docker-compose.yml)

### Phase 2: Core Game Engine (Go Domain)
- `piece.go`: 7 tetromino definitions with 4 rotation states each, SRS wall kick offset tables
- `board.go`: 10x20 grid, `IsValid(piece)` collision detection, `Lock(piece)`, `ClearLines() int`, `AddGarbageLines(count, gapCol)`, `IsTopOut()`
- `player.go`: Player entity with board, score, level, 7-bag randomizer, hold piece, next piece
- `game.go`: Game aggregate with Human + AI players, state machine (Waiting -> Playing -> Over)
- `scoring.go`: Line clear scoring (100/300/500/800 * (level+1)), garbage line rules (0/1/2/4 for single/double/triple/tetris), level speed curve
- `event.go`: Domain events (GameCreated, GameStarted, GameTick, LinesCleared, GarbageSent, GameOver) with typed payloads
- **Write unit tests for all domain logic** (collision, rotation, line clearing, scoring, garbage)

### Phase 3: AI Player (Haiku primary + heuristic fallback)
- `ports/ai_player.go`: `AIPlayer` interface with `ChooseMove(ctx, board, pieceType) -> Placement{Rotation, X}`
- `adapters/ai/llm.go`: Primary AI -- sends board state to Claude Haiku 4.5 via Anthropic API
  - Compact text representation of board + current piece
  - Parses JSON response `{"rotation": N, "x": N}`
  - Falls back to heuristic on timeout (>500ms), API error, or invalid response
- `adapters/ai/heuristic.go`: Fallback AI -- evaluates all placements with weighted scoring:
  - Aggregate height (weight: -0.51)
  - Complete lines (weight: +0.76)
  - Holes (weight: -0.36)
  - Bumpiness (weight: -0.18)
- `adapters/ai/hybrid.go`: Orchestrator -- tries LLM first, falls back to heuristic
  - Auto-switches to heuristic-only when tick interval < 300ms (high levels)
- Difficulty control: move delay (200-800ms)
- Unit tests with known board states
- Requires `ANTHROPIC_API_KEY` env var

### Phase 4: HTTP + SSE Layer
- `adapters/http/handler.go`: REST endpoints
  - `POST /api/game/new` -> `{"gameId": "..."}`
  - `POST /api/game/{id}/start` -> starts both tick loops
  - `POST /api/game/{id}/move` -> body `{"action": "left|right|rotateCW|rotateCCW|softDrop|hardDrop|hold"}`
  - `GET /api/game/{id}/state` -> current `GameTickPayload`
- `adapters/sse/handler.go`: SSE endpoint at `/api/events?gameId={id}`, streams `GameTick` and `GameOver` events
- `adapters/http/middleware.go`: CORS + access logging
- `app/game_service.go`: Creates sessions, runs per-player tick goroutines, drains human input channel, invokes AI moves
- `cmd/tetris-server/main.go`: Wire everything up, graceful shutdown
- Verify with curl that SSE streams work

### Phase 5: Frontend Game UI
- `app/page.tsx`: Start screen with title, difficulty selector, "Start Game" button
- `app/game/page.tsx`: Side-by-side layout (flex, centered, dark background)
- `components/tetris-board.tsx`: 10x20 CSS grid, cells colored by piece type, ghost piece with opacity, active piece overlay
- `components/next-piece-preview.tsx`, `hold-piece.tsx`, `score-panel.tsx`
- `components/game-over-modal.tsx`: Winner announcement, final stats, "Play Again" button
- `hooks/use-game-state.ts`: SSE via EventSource, parses `GameTick` events into React state
- `hooks/use-player-input.ts`: Keyboard listener (arrows, space, z, c) -> POST `/api/game/{id}/move`
- `hooks/use-game-actions.ts`: TanStack Query mutations for create/start game
- `lib/types.ts`: TypeScript types mirroring Go `GameTickPayload`, `PlayerSnapshot`, `PieceState`
- `lib/constants.ts`: Board dimensions, piece colors (cyan/yellow/purple/green/red/blue/orange)
- Standard Tetris key bindings: Left/Right arrows = move, Up = rotate CW, Down = soft drop, Space = hard drop, Z = rotate CCW, C = hold

### Phase 6: Polish & Competitive Mechanics
- Garbage line visual indicator (flash on receiving board)
- Line clear animation (brief flash/fade)
- Game over detection and winner display
- Stats: lines cleared, score, pieces placed, game duration

### Phase 7: Infrastructure
- `deployments/Dockerfile`: Multi-stage Go build -> distroless
- `deployments/Dockerfile.web`: Multi-stage Next.js standalone build
- `deployments/docker-compose.yml`: tetris-server (8080) + web (3000)
- `deployments/Caddyfile`: Reverse proxy
- Verify `docker compose up --build` runs the full stack

## Key Design Decisions

1. **Server-authoritative**: All game state lives on the Go backend. Frontend only renders. Prevents cheating, ensures identical rules for both players.
2. **SSE (not WebSocket)**: Follows omo pattern. Unidirectional server-to-client is sufficient since human input uses REST POST. Simpler, browser-native.
3. **Independent tick timers**: Each player has their own gravity timer based on their level. Human input is processed immediately for responsiveness.
4. **7-bag randomizer**: Standard Tetris randomization. Each player gets independent bags.
5. **No persistence**: In-memory only. Keeps the project simple. High scores can be added later.
6. **LLM-powered AI (Haiku primary + heuristic fallback)**:
   - Primary AI uses Claude Haiku 4.5 via Anthropic API to decide piece placement
   - Board state sent as compact text grid, response is `{"rotation": N, "x": N}`
   - Falls back to heuristic AI on: API timeout (>500ms), API error, invalid response, or high game speed (tick < 300ms)
   - Heuristic fallback uses weighted evaluation: aggregate height (-0.51), complete lines (+0.76), holes (-0.36), bumpiness (-0.18)
   - Cost: ~$0.0001/game (~10,000 games per dollar) with Haiku pricing ($1/1M input, $5/1M output)
   - Requires `ANTHROPIC_API_KEY` environment variable

## Communication Protocol

```
Human keyboard -> POST /api/game/{id}/move -> Go processes move -> publishes GameTick event
                                                                          |
AI goroutine -> evaluates board -> executes placement -> publishes GameTick event
                                                                          |
                                          SSE /api/events?gameId={id} <---+
                                                    |
                                          Frontend renders both boards
```

## Verification

1. `make build` compiles the Go binary
2. `make test` passes all domain + AI unit tests
3. `make dev-backend` + `make dev-frontend` runs locally
4. Open browser -> start game -> human can play with keyboard -> AI plays alongside
5. Line clears send garbage to opponent -> garbage appears on their board
6. Game ends when one player tops out -> winner displayed
7. `docker compose up --build` runs the full stack
