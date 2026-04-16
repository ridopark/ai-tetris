package app

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/ridopark/ai-tetris/backend/internal/domain"
	"github.com/ridopark/ai-tetris/backend/internal/ports"
	"github.com/rs/zerolog"
)

type GameSession struct {
	game       *domain.Game
	cancel     context.CancelFunc
	humanCh    chan domain.Action
	ai         ports.AIPlayer
	difficulty int
	mu         sync.RWMutex
}

type GameService struct {
	games    map[string]*GameSession
	eventBus ports.EventBus
	aiFactory ports.AIFactory
	notifier ports.Notifier
	mu       sync.RWMutex
	log      zerolog.Logger
}

func NewGameService(eventBus ports.EventBus, aiFactory ports.AIFactory, notifier ports.Notifier, log zerolog.Logger) *GameService {
	svc := &GameService{
		games:     make(map[string]*GameSession),
		eventBus:  eventBus,
		aiFactory: aiFactory,
		notifier:  notifier,
		log:       log.With().Str("component", "game-service").Logger(),
	}
	go svc.reapSessions()
	return svc
}

// reapSessions removes finished games after 5 minutes.
func (s *GameService) reapSessions() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		s.mu.Lock()
		for id, session := range s.games {
			session.mu.RLock()
			state := session.game.State
			session.mu.RUnlock()
			if state == domain.GameOver {
				delete(s.games, id)
			}
		}
		s.mu.Unlock()
	}
}

func (s *GameService) CreateGame(difficulty int) string {
	if difficulty < 1 {
		difficulty = 1
	}
	if difficulty > 10 {
		difficulty = 10
	}
	id := uuid.New().String()[:8]
	game := domain.NewGame(id)
	session := &GameSession{
		game:       game,
		humanCh:    make(chan domain.Action, 32),
		ai:         s.aiFactory.ForDifficulty(difficulty),
		difficulty: difficulty,
	}
	s.mu.Lock()
	s.games[id] = session
	s.mu.Unlock()

	s.publishEvent(id, domain.EventGameCreated, game.Snapshot())
	s.log.Info().Str("gameId", id).Int("difficulty", difficulty).Msg("game created")
	return id
}

func (s *GameService) StartGame(gameID string) error {
	session := s.getSession(gameID)
	if session == nil {
		return errGameNotFound(gameID)
	}

	session.mu.Lock()
	err := session.game.Start()
	session.mu.Unlock()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithCancel(context.Background())
	session.cancel = cancel

	go s.runHumanLoop(ctx, session)
	go s.runAILoop(ctx, session)

	s.publishSnapshot(session)
	s.log.Info().Str("gameId", gameID).Msg("game started")

	if s.notifier != nil {
		s.notifier.Send(ctx, "game-start-"+gameID,
			fmt.Sprintf("🎮 **Game started** (difficulty %d/10)\nGame ID: `%s`", session.difficulty, gameID),
			0x3498db)
	}

	return nil
}

func (s *GameService) ProcessMove(gameID string, action domain.Action) error {
	session := s.getSession(gameID)
	if session == nil {
		return errGameNotFound(gameID)
	}
	select {
	case session.humanCh <- action:
	default:
		// Drop input if buffer full
	}
	return nil
}

func (s *GameService) GetState(gameID string) (*domain.GameTickPayload, error) {
	session := s.getSession(gameID)
	if session == nil {
		return nil, errGameNotFound(gameID)
	}
	session.mu.RLock()
	snap := session.game.Snapshot()
	session.mu.RUnlock()
	return &snap, nil
}

func (s *GameService) runHumanLoop(ctx context.Context, session *GameSession) {
	for {
		session.mu.RLock()
		level := session.game.Human.Level
		alive := session.game.Human.Alive
		state := session.game.State
		session.mu.RUnlock()

		if !alive || state != domain.GamePlaying {
			return
		}

		tick := domain.TickInterval(level)
		timer := time.NewTimer(tick)

		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case action := <-session.humanCh:
			timer.Stop()
			session.mu.Lock()
			linesCleared, _ := session.game.ProcessMove("human", action)
			if linesCleared > 0 {
				garbage := domain.GarbageLines(linesCleared)
				if garbage > 0 {
					s.publishEvent(session.game.ID, domain.EventGarbageSent, nil)
				}
			}
			session.mu.Unlock()
			s.publishSnapshot(session)
		case <-timer.C:
			session.mu.Lock()
			session.game.Tick("human")
			session.mu.Unlock()
			s.publishSnapshot(session)
		}
	}
}

func (s *GameService) isAIActive(session *GameSession) bool {
	session.mu.RLock()
	defer session.mu.RUnlock()
	return session.game.AI.Alive && session.game.State == domain.GamePlaying
}

func (s *GameService) runAILoop(ctx context.Context, session *GameSession) {
	for {
		if !s.isAIActive(session) {
			return
		}

		session.mu.RLock()
		current := session.game.AI.Current
		board := session.game.AI.Board.Clone()
		level := session.game.AI.Level
		session.mu.RUnlock()

		if current == nil {
			time.Sleep(50 * time.Millisecond)
			continue
		}

		tickInterval := domain.TickInterval(level)

		// AI decides where to place the piece
		placement, err := session.ai.ChooseMove(ctx, board, current.Type)
		if err != nil {
			s.log.Warn().Err(err).Msg("AI move failed, using gravity only")
			time.Sleep(tickInterval)
			session.mu.Lock()
			session.game.Tick("ai")
			session.mu.Unlock()
			s.publishSnapshot(session)
			continue
		}

		// Execute placement step-by-step with delays to look human-like
		// Faster at higher difficulty
		moveDelay := time.Duration(100-session.difficulty*5) * time.Millisecond
		if moveDelay < 30*time.Millisecond {
			moveDelay = 30 * time.Millisecond
		}

		// Step 1: Rotate to target (one rotation at a time with delay)
		for s.isAIActive(session) {
			session.mu.RLock()
			ai := session.game.AI
			if ai.Current == nil || ai.Current.Rotation == placement.Rotation {
				session.mu.RUnlock()
				break
			}
			session.mu.RUnlock()

			session.mu.Lock()
			session.game.ProcessMove("ai", domain.ActionRotateCW)
			session.mu.Unlock()
			s.publishSnapshot(session)

			select {
			case <-ctx.Done():
				return
			case <-time.After(moveDelay):
			}
		}

		// Step 2: Move to target X (one column at a time with delay)
		for s.isAIActive(session) {
			session.mu.RLock()
			ai := session.game.AI
			if ai.Current == nil || ai.Current.X == placement.X {
				session.mu.RUnlock()
				break
			}
			dir := domain.ActionRight
			if ai.Current.X > placement.X {
				dir = domain.ActionLeft
			}
			session.mu.RUnlock()

			session.mu.Lock()
			session.game.ProcessMove("ai", dir)
			session.mu.Unlock()
			s.publishSnapshot(session)

			select {
			case <-ctx.Done():
				return
			case <-time.After(moveDelay):
			}
		}

		// Step 3: Let gravity drop the piece naturally via soft drops
		// Track pieces placed to detect when the current piece locks
		session.mu.RLock()
		piecesBeforeDrop := session.game.AI.PiecesPlaced
		session.mu.RUnlock()

		for s.isAIActive(session) {
			session.mu.RLock()
			ai := session.game.AI
			if ai.PiecesPlaced > piecesBeforeDrop || ai.Current == nil {
				session.mu.RUnlock()
				break
			}
			prevY := -1
			if ai.Current != nil {
				prevY = ai.Current.Y
			}
			session.mu.RUnlock()

			// Try soft drop
			session.mu.Lock()
			session.game.ProcessMove("ai", domain.ActionSoftDrop)
			newY := -1
			if session.game.AI.Current != nil {
				newY = session.game.AI.Current.Y
			}
			session.mu.Unlock()
			s.publishSnapshot(session)

			// If soft drop didn't move the piece, it's at the bottom -- use Tick to lock it
			if prevY == newY {
				session.mu.Lock()
				session.game.Tick("ai")
				session.mu.Unlock()
				s.publishSnapshot(session)
				break
			}

			select {
			case <-ctx.Done():
				return
			case <-time.After(moveDelay / 2):
			}
		}

		// Brief pause before next piece (faster at higher difficulty)
		pauseDelay := time.Duration(200-session.difficulty*15) * time.Millisecond
		if pauseDelay < 50*time.Millisecond {
			pauseDelay = 50 * time.Millisecond
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(pauseDelay):
		}
	}
}

func (s *GameService) publishSnapshot(session *GameSession) {
	session.mu.RLock()
	snap := session.game.Snapshot()
	snap.AIMode = s.aiFactory.AIMode()
	snap.Difficulty = session.difficulty
	state := session.game.State
	session.mu.RUnlock()

	eventType := domain.EventGameTick
	if state == domain.GameOver {
		eventType = domain.EventGameOver
		if session.cancel != nil {
			session.cancel()
		}
		if s.notifier != nil {
			winner := snap.Winner
			if winner == "" {
				winner = "Draw"
			}
			color := 0xf39c12
			if winner == "human" {
				color = 0x2ecc71
			} else if winner == "ai" {
				color = 0xe74c3c
			}
			s.notifier.Send(context.Background(), "game-over-"+session.game.ID,
				fmt.Sprintf("🏆 **Game Over** — %s wins!\nHuman: %d pts, %d lines | AI: %d pts, %d lines\nDifficulty: %d/10",
					winner, snap.Human.Score, snap.Human.LinesCleared, snap.AI.Score, snap.AI.LinesCleared, session.difficulty),
				color)
		}
	}
	s.publishEvent(session.game.ID, eventType, snap)
}

func (s *GameService) publishEvent(gameID string, eventType domain.EventType, payload interface{}) {
	s.eventBus.Publish(domain.Event{
		Type:       eventType,
		GameID:     gameID,
		OccurredAt: time.Now(),
		Payload:    payload,
	})
}

func (s *GameService) getSession(gameID string) *GameSession {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.games[gameID]
}

type gameNotFoundError struct {
	id string
}

func (e *gameNotFoundError) Error() string {
	return "game not found: " + e.id
}

func errGameNotFound(id string) error {
	return &gameNotFoundError{id: id}
}
