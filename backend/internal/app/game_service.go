package app

import (
	"context"
	"fmt"
	"strings"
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
	opponents  []ports.Opponent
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
	opponents := s.aiFactory.Opponents(difficulty)
	opponentIDs := make([]string, len(opponents))
	for i, o := range opponents {
		opponentIDs[i] = o.ID
	}
	game := domain.NewGame(id, opponentIDs)
	session := &GameSession{
		game:       game,
		humanCh:    make(chan domain.Action, 32),
		opponents:  opponents,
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
	for _, opponent := range session.opponents {
		go s.runAILoop(ctx, session, opponent)
	}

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
		level := session.game.Human().Level
		alive := session.game.Human().Alive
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
			linesCleared, _ := session.game.ProcessMove(domain.HumanID, action)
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
			session.game.Tick(domain.HumanID)
			session.mu.Unlock()
			s.publishSnapshot(session)
		}
	}
}

func (s *GameService) isAIActive(session *GameSession, bot *domain.Player) bool {
	session.mu.RLock()
	defer session.mu.RUnlock()
	return bot.Alive && session.game.State == domain.GamePlaying
}

func (s *GameService) runAILoop(ctx context.Context, session *GameSession, opponent ports.Opponent) {
	bot := session.game.Player(opponent.ID)
	for {
		if !s.isAIActive(session, bot) {
			return
		}

		session.mu.RLock()
		current := bot.Current
		board := bot.Board.Clone()
		level := bot.Level
		session.mu.RUnlock()

		if current == nil {
			time.Sleep(50 * time.Millisecond)
			continue
		}

		tickInterval := domain.TickInterval(level)

		// AI decides where to place the piece
		placement, err := opponent.Player.ChooseMove(ctx, board, current.Type)
		if err != nil {
			s.log.Warn().Err(err).Str("player", opponent.ID).Msg("AI move failed, using gravity only")
			time.Sleep(tickInterval)
			session.mu.Lock()
			session.game.Tick(opponent.ID)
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
		for s.isAIActive(session, bot) {
			session.mu.RLock()
			if bot.Current == nil || bot.Current.Rotation == placement.Rotation {
				session.mu.RUnlock()
				break
			}
			session.mu.RUnlock()

			session.mu.Lock()
			session.game.ProcessMove(opponent.ID, domain.ActionRotateCW)
			session.mu.Unlock()
			s.publishSnapshot(session)

			select {
			case <-ctx.Done():
				return
			case <-time.After(moveDelay):
			}
		}

		// Step 2: Move to target X (one column at a time with delay)
		for s.isAIActive(session, bot) {
			session.mu.RLock()
			if bot.Current == nil || bot.Current.X == placement.X {
				session.mu.RUnlock()
				break
			}
			dir := domain.ActionRight
			if bot.Current.X > placement.X {
				dir = domain.ActionLeft
			}
			session.mu.RUnlock()

			session.mu.Lock()
			session.game.ProcessMove(opponent.ID, dir)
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
		piecesBeforeDrop := bot.PiecesPlaced
		session.mu.RUnlock()

		for s.isAIActive(session, bot) {
			session.mu.RLock()
			if bot.PiecesPlaced > piecesBeforeDrop || bot.Current == nil {
				session.mu.RUnlock()
				break
			}
			prevY := -1
			if bot.Current != nil {
				prevY = bot.Current.Y
			}
			session.mu.RUnlock()

			// Try soft drop
			session.mu.Lock()
			session.game.ProcessMove(opponent.ID, domain.ActionSoftDrop)
			newY := -1
			if bot.Current != nil {
				newY = bot.Current.Y
			}
			session.mu.Unlock()
			s.publishSnapshot(session)

			// If soft drop didn't move the piece, it's at the bottom -- use Tick to lock it
			if prevY == newY {
				session.mu.Lock()
				session.game.Tick(opponent.ID)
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
			if winner == domain.HumanID {
				color = 0x2ecc71
			} else if snap.Winner != "" {
				color = 0xe74c3c
			}
			scores := make([]string, len(snap.Players))
			for i, p := range snap.Players {
				scores[i] = fmt.Sprintf("%s: %d pts, %d lines", p.ID, p.Score, p.LinesCleared)
			}
			s.notifier.Send(context.Background(), "game-over-"+session.game.ID,
				fmt.Sprintf("🏆 **Game Over** — %s wins!\n%s\nDifficulty: %d/10",
					winner, strings.Join(scores, " | "), session.difficulty),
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
