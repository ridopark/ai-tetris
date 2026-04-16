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

### AI Strategy

The AI uses a hybrid approach:
- **Claude Haiku** evaluates the board and picks placements (called every Nth move based on difficulty)
- **Heuristic fallback** scores all possible placements by aggregate height, line clears, holes, and bumpiness
- At high game speeds, switches to heuristic-only to avoid latency
- Cost: ~$0.01 per game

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
cd apps/web && STATIC_EXPORT=1 NEXT_PUBLIC_API_URL=https://api.tetris.ridopark.com npm run build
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
