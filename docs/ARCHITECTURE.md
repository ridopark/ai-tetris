# AI Tetris -- Architecture

## System Overview

```
                    PRODUCTION
 ┌─────────────────────────────────────────────────┐
 │                                                 │
 │  Browser (ai-tetris.ridopark.com)               │
 │  ┌───────────────────────────────────────────┐  │
 │  │  Next.js 15 Static Site                   │  │
 │  │  (Cloudflare Pages -- $0)                 │  │
 │  │                                           │  │
 │  │  Landing Page ──→ Game Page               │  │
 │  │  - Difficulty selector  - Tetris boards   │  │
 │  │  - Hero mockup          - Score panels    │  │
 │  │  - Feature sections     - Touch controls  │  │
 │  │                         - Audio (WebAudio)│  │
 │  └────────┬──────────────────┬───────────────┘  │
 │           │ REST (moves)     │ SSE (state)      │
 │           ▼                  ▼                  │
 │  ┌───────────────────────────────────────────┐  │
 │  │  Go Backend (api.tetris.ridopark.com)     │  │
 │  │  (OCI Free Tier ARM64 + Caddy + systemd) │  │
 │  │                                           │  │
 │  │  ┌─────────┐  ┌──────────┐  ┌─────────┐  │  │
 │  │  │  HTTP   │  │   SSE    │  │ Discord │  │  │
 │  │  │ Handler │  │ Handler  │  │Notifier │  │  │
 │  │  └────┬────┘  └────┬─────┘  └────┬────┘  │  │
 │  │       │             │             │       │  │
 │  │  ┌────▼─────────────▼─────────────▼────┐  │  │
 │  │  │         Game Service                │  │  │
 │  │  │  - Session management               │  │  │
 │  │  │  - Human tick loop (goroutine)      │  │  │
 │  │  │  - AI tick loop (goroutine)         │  │  │
 │  │  │  - Event publishing                 │  │  │
 │  │  └────────────┬───────────────────────┘  │  │
 │  │               │                          │  │
 │  │  ┌────────────▼───────────────────────┐  │  │
 │  │  │         Domain Layer               │  │  │
 │  │  │  Game  Player  Board  Piece        │  │  │
 │  │  │  Scoring  Events  Actions          │  │  │
 │  │  └───────────────────────────────────┘  │  │
 │  │               │                          │  │
 │  │  ┌────────────▼───────────────────────┐  │  │
 │  │  │         Hybrid AI                  │  │  │
 │  │  │  ┌──────────┐  ┌───────────────┐  │  │  │
 │  │  │  │  Claude   │  │  Heuristic   │  │  │  │
 │  │  │  │  Haiku    │──│  Fallback    │  │  │  │
 │  │  │  │ (every    │  │  (weighted   │  │  │  │
 │  │  │  │  Nth move)│  │  evaluation) │  │  │  │
 │  │  │  └─────┬─────┘  └─────────────┘  │  │  │
 │  │  └────────┼──────────────────────────┘  │  │
 │  └───────────┼─────────────────────────────┘  │
 │              │                                 │
 │              ▼                                 │
 │   Anthropic API (Claude Haiku 4.5)            │
 │   ~$0.01/game                                  │
 └─────────────────────────────────────────────────┘
```

## Backend (Go -- Hexagonal Architecture)

```
backend/
├── cmd/tetris-server/
│   └── main.go                    Entry point: wires everything, graceful shutdown
│
├── internal/
│   ├── domain/                    CORE BUSINESS LOGIC (no external deps)
│   │   ├── piece.go              7 tetrominoes, SRS rotation, wall kick tables
│   │   ├── board.go              10x20 grid, collision, line clear, garbage, metrics
│   │   ├── player.go            Player state, 7-bag randomizer, hold, 5-piece queue
│   │   ├── game.go              Aggregate root: state machine, move processing
│   │   ├── scoring.go           Score calc, garbage rules, level speed curve
│   │   ├── event.go             Event types, snapshots for SSE streaming
│   │   └── domain_test.go       18 unit tests
│   │
│   ├── ports/                     INTERFACES
│   │   ├── ai_player.go         AIPlayer + AIFactory interfaces
│   │   └── event_bus.go         EventBus interface (publish/subscribe)
│   │
│   ├── app/                       APPLICATION SERVICES
│   │   └── game_service.go      Session mgmt, tick loops, AI goroutine, Discord
│   │
│   ├── adapters/                  IMPLEMENTATIONS
│   │   ├── ai/
│   │   │   ├── llm.go           Claude Haiku API (board→JSON placement)
│   │   │   ├── heuristic.go     Weighted eval: height, holes, lines, bumpiness
│   │   │   ├── hybrid.go        LLM primary + heuristic fallback, cost control
│   │   │   └── heuristic_test.go
│   │   ├── http/
│   │   │   ├── handler.go       REST: /api/game/new, /start, /move, /state
│   │   │   └── middleware.go    CORS + access logging
│   │   ├── sse/
│   │   │   └── handler.go       SSE: /api/events?gameId= (real-time streaming)
│   │   ├── discord/
│   │   │   └── notifier.go      Webhook: visits, game events, LLM status
│   │   └── eventbus/memory/
│   │       └── bus.go           In-memory sync event bus
│   │
│   └── config/
│       └── config.go            Env-based config (PORT, API keys, etc.)
```

## Frontend (Next.js 15 -- Static Export)

```
apps/web/
├── app/
│   ├── layout.tsx                 Root layout (dark theme, Geist Mono font)
│   ├── page.tsx                   Landing page (hero, features, difficulty, CTA)
│   ├── game/page.tsx              Game page (side-by-side boards, responsive)
│   └── globals.css                Animations (damage float, line clear, particles)
│
├── components/
│   ├── tetris-board.tsx           10x20 CSS grid, neon glow, ghost piece
│   ├── next-queue.tsx             5-piece upcoming queue
│   ├── next-piece-preview.tsx     Single piece preview (4x2 grid)
│   ├── hold-piece.tsx             Hold piece display
│   ├── score-panel.tsx            Score / Level / Lines
│   ├── game-over-modal.tsx        Winner display + stats + Play Again
│   ├── damage-popup.tsx           Animated "+N" on line clears
│   ├── touch-controls.tsx         Mobile button pad
│   ├── header.tsx                 Sticky nav with hamburger menu
│   ├── footer.tsx                 Simple footer
│   └── piece-shapes.ts            Preview shape data
│
├── hooks/
│   ├── use-game-state.ts          SSE subscription → React state + audio triggers
│   ├── use-player-input.ts        Keyboard handler → REST POST + sound effects
│   ├── use-game-actions.ts        Create/start game API calls
│   ├── use-swipe.ts               Touch swipe gestures
│   └── use-is-mobile.ts           Responsive breakpoint detection
│
└── lib/
    ├── api.ts                     API_URL from NEXT_PUBLIC_API_URL
    ├── audio.ts                   Web Audio: chiptune music + synthesized SFX
    ├── types.ts                   TypeScript types matching Go snapshots
    ├── constants.ts               Board dims, TETR.IO neon colors, key bindings
    └── utils.ts                   cn() helper
```

## Infrastructure & Deployment

```
deployments/
├── Dockerfile                     Go multi-stage → distroless (Docker dev)
├── Dockerfile.web                 Next.js standalone (Docker dev)
├── docker-compose.yml             Local Docker stack
├── Caddyfile                      Reverse proxy config
└── systemd/
    └── tetris-server.service      Production systemd unit

.github/workflows/
└── ci.yml                         GitHub Actions: test → build → deploy
                                   (production environment with approval gate)

scripts/
├── start.sh                       Local dev: tmux sessions + .env loading
└── shutdown.sh                    Stop tmux sessions + kill ports
```

## Data Flow

```
1. GAME START
   Browser POST /api/game/new {difficulty:5}
   → GameService.CreateGame() → returns gameId
   → Discord: "Game started (difficulty 5/10)"

   Browser POST /api/game/{id}/start
   → Spawns 2 goroutines: humanLoop + aiLoop
   → Browser opens EventSource /api/events?gameId={id}

2. HUMAN PLAYS
   Keypress → POST /api/game/{id}/move {action:"left"}
   → GameService.ProcessMove() → humanCh channel
   → humanLoop drains channel, applies move
   → Publishes GameTick event → SSE → Browser re-renders

3. AI PLAYS (concurrent goroutine)
   aiLoop reads board state
   → Every Nth move: Claude Haiku API call (board text → JSON placement)
   → Other moves: heuristic evaluation (all rotations x positions)
   → Executes step-by-step: rotate → slide → soft drop (human-like)
   → Publishes GameTick event → SSE → Browser re-renders

4. COMPETITIVE
   Player clears 2+ lines → garbage sent to opponent
   → opponent.Board.AddGarbageLines()
   → If topped out → Game Over → Discord notification

5. GAME OVER
   Either player tops out → GameState = GameOver
   → EventGameOver → SSE → GameOverModal with stats
   → Discord: "Game Over -- human wins! Score: X, Lines: Y"
```

## AI Strategy

### Hybrid AI (LLM + Heuristic)

The AI uses Claude Haiku as its primary brain with a weighted heuristic as fallback.

**LLM (Claude Haiku 4.5):**
- Receives compact board state (bottom 8 rows as text grid)
- System prompt forces JSON-only output: `{"rotation":N,"x":N}`
- Validates placement, tries nearby positions if LLM is off by 1-2 columns
- Called every Nth move to control cost (N varies by difficulty)

**Heuristic Fallback:**
- Evaluates all possible (rotation, column) placements
- Scores each by weighted sum:
  - Aggregate height: -0.51 (minimize)
  - Complete lines: +0.76 (maximize)
  - Holes: -0.36 (minimize)
  - Bumpiness: -0.18 (minimize)
- At lower difficulty, randomly picks from top N% of placements

**Cost Control:**
| Difficulty | LLM frequency | Cost/game | Games/dollar |
|---|---|---|---|
| 1-5 (Easy) | Every 6th move | ~$0.007 | ~140 |
| 6-9 (Hard) | Every 4th move | ~$0.01 | ~100 |
| 10 (Impossible) | Every 2nd move | ~$0.02 | ~50 |

**Failover:**
- LLM timeout (3s) → heuristic
- LLM API error → heuristic + Discord alert (once)
- LLM recovery → Discord notification
- High game speed (tick < 300ms) → heuristic only

## Discord Notifications

| Event | Message | Cooldown |
|---|---|---|
| Server start | "AI Tetris server started" | 5 min |
| Page visit | "New visitor" | 5 min |
| Game start | "Game started (difficulty X/10)" | per game |
| Game over | "Game Over -- winner! Scores..." | per game |
| LLM failure | "Claude Haiku AI is down" | 5 min (state transition only) |
| LLM recovery | "Claude Haiku is back online" | 5 min (state transition only) |

## Cost Structure

| Component | Monthly Cost |
|---|---|
| Cloudflare Pages (frontend) | $0 |
| Cloudflare DNS/SSL | $0 |
| OCI ARM64 VM (backend) | $0 (free tier) |
| Claude Haiku API | ~$0.01/game |
| Discord webhooks | $0 |
| **Total fixed cost** | **$0** |
