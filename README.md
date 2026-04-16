# AI Tetris

Competitive Tetris where you play against an AI opponent powered by Claude Haiku -- side by side, in real-time.

**Live:** [ai-tetris.ridopark.com](https://ai-tetris.ridopark.com)

## Features

- **Human vs AI** -- classic Tetris with a Claude-powered opponent on the right
- **Adjustable difficulty** -- 1 (easy) to 10 (impossible), controls how often the AI uses LLM vs heuristic
- **Competitive mechanics** -- clear 2+ lines to send garbage to your opponent
- **Real-time streaming** -- both boards update live via Server-Sent Events
- **Sound & music** -- synthesized chiptune Korobeiniki theme and retro sound effects (Web Audio API, no files)
- **Mobile friendly** -- touch controls, swipe gestures, responsive layout
- **TETR.IO-inspired design** -- dark theme, neon glow effects, ghost piece, 5-piece next queue

## Tech Stack

| Layer | Technology |
|---|---|
| Frontend | Next.js 15, React 19, TypeScript, Tailwind CSS 4 |
| Backend | Go 1.24, hexagonal architecture, SSE streaming |
| AI Brain | Claude Haiku 4.5 (primary) + weighted heuristic (fallback) |
| Hosting | Cloudflare Pages (frontend), OCI Free Tier ARM64 (backend) |
| CI/CD | GitHub Actions with production approval gate |
| Notifications | Discord webhooks (visits, games, AI status) |

## How It Works

1. **Start a game** -- pick difficulty, click Play Now
2. **You play** -- keyboard (arrows, space, Z, C) or touch controls
3. **AI plays alongside** -- rotates, slides, and drops pieces with human-like timing
4. **Send garbage** -- clear 2+ lines to push garbage rows onto the AI's board
5. **Win** -- the opponent whose board fills up first loses

### How the AI Brain Works

The AI uses Claude Haiku as its primary brain with a weighted heuristic as fallback.

#### 1. Board State Capture

The Go backend snapshots the AI's board (bottom 8 rows to save tokens) and sends it to Haiku:

```
Tetris board (bottom 8 rows, '.'=empty '#'=filled):
..........
..........
..........
..........
..#.......
..##......
.###.##.#.
####.#####
Piece: T. Rotations 0-3, X=left column (0-9).
Reply ONLY: {"rotation":N,"x":N}
```

#### 2. API Call to Claude Haiku

- **Model**: `claude-haiku-4-5-20251001`
- **System prompt**: Forces JSON-only output -- no explanation, no markdown
- **Max tokens**: 30 (keeps responses short)
- **Timeout**: 3 seconds

#### 3. Parse & Validate

Haiku responds with `{"rotation":2,"x":4}`. The backend:
- Extracts JSON from the response
- Validates the placement is legal on the board
- If invalid, tries nearby X positions (LLM is sometimes off by 1-2 columns)
- If still invalid, falls back to heuristic

#### 4. Human-Like Execution

The AI doesn't instant-drop. It moves like a human:
- Rotates one step at a time (80ms between each)
- Slides left/right one column at a time (80ms between each)
- Soft drops row by row (40ms per row) instead of hard dropping

#### 5. Cost Control

Haiku isn't called for every piece:

| Difficulty | Haiku called | Other moves | Cost/game |
|---|---|---|---|
| 1-5 (Easy) | Every 6th piece | Heuristic | ~$0.007 |
| 6-9 (Hard) | Every 4th piece | Heuristic | ~$0.01 |
| 10 (Impossible) | Every 2nd piece | Heuristic | ~$0.02 |

#### 6. Fallback Chain

```
Haiku API call
  |-- Success --> use LLM placement
  |-- Timeout (>3s) --> heuristic
  |-- API error --> heuristic + Discord alert (once)
  |-- Invalid JSON --> heuristic
  |-- Invalid placement --> try nearby positions --> heuristic
```

Discord alerts fire only on state transitions (not every move).

#### The Heuristic Fallback

When the heuristic plays instead of Haiku, it:
1. Tries every possible (rotation, column) combination
2. Simulates dropping the piece to the bottom
3. Scores the resulting board: aggregate height (-0.51), lines cleared (+0.76), holes (-0.36), bumpiness (-0.18)
4. At lower difficulties, randomly picks from the top N% of moves instead of always the best

**Code**: `backend/internal/adapters/ai/llm.go` (Haiku), `heuristic.go` (evaluation), `hybrid.go` (orchestration)

## Local Development

```bash
# Prerequisites: Go 1.24+, Node.js 22+

# Clone
git clone https://github.com/ridopark/ai-tetris.git
cd ai-tetris

# Set up environment
cp .env.example .env
# Edit .env with your ANTHROPIC_API_KEY (optional -- falls back to heuristic)

# Start both services (tmux)
./scripts/start.sh

# Or run separately
make dev-backend    # Go server on :8082
make dev-frontend   # Next.js on :3002

# Run tests
make test

# Build
make build
```

Open [http://localhost:3002](http://localhost:3002) to play.

## Project Structure

```
ai-tetris/
├── backend/                 Go backend (hexagonal architecture)
│   ├── cmd/tetris-server/   Entry point
│   └── internal/
│       ├── domain/          Game engine (board, pieces, scoring)
│       ├── ports/           Interfaces (AIPlayer, EventBus)
│       ├── app/             Game service (sessions, tick loops)
│       └── adapters/        HTTP, SSE, AI (LLM + heuristic), Discord
├── apps/web/                Next.js 15 frontend
│   ├── app/                 Pages (landing, game)
│   ├── components/          UI (board, panels, controls)
│   ├── hooks/               SSE, keyboard, swipe, audio
│   └── lib/                 Types, audio engine, constants
├── deployments/             Docker, systemd, Caddyfile
├── scripts/                 Dev server start/stop
├── docs/                    Architecture, implementation plan
└── .github/workflows/       CI/CD pipeline
```

## Controls

| Action | Keyboard | Touch |
|---|---|---|
| Move left/right | Arrow Left/Right | Swipe or buttons |
| Rotate CW | Arrow Up | Button |
| Rotate CCW | Z | Button |
| Soft drop | Arrow Down | Swipe down or button |
| Hard drop | Space | DROP button |
| Hold piece | C | HOLD button |

## Deployment

Frontend deploys to Cloudflare Pages as a static export. Backend cross-compiles to ARM64 and runs on OCI Free Tier via systemd + Caddy.

```bash
# Manual deploy
cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o tetris-server ./cmd/tetris-server
scp tetris-server ubuntu@<oci-vm>:/opt/ai-tetris/
ssh ubuntu@<oci-vm> "sudo systemctl restart tetris-server"

# Frontend
cd apps/web && STATIC_EXPORT=1 NEXT_PUBLIC_API_URL=https://tetris-api.ridopark.com npm run build
npx wrangler pages deploy out/ --project-name=ai-tetris
```

Or push to `master` -- GitHub Actions handles it automatically.

## Cost

| Component | Cost |
|---|---|
| Cloudflare Pages | $0 |
| OCI VM (backend) | $0 (free tier) |
| Claude Haiku API | ~$0.01/game |
| **Monthly fixed** | **$0** |

## License

MIT
