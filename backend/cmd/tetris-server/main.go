package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ridopark/ai-tetris/backend/internal/adapters/ai"
	"github.com/ridopark/ai-tetris/backend/internal/adapters/discord"
	"github.com/ridopark/ai-tetris/backend/internal/adapters/eventbus/memory"
	httpAdapter "github.com/ridopark/ai-tetris/backend/internal/adapters/http"
	"github.com/ridopark/ai-tetris/backend/internal/adapters/sse"
	"github.com/ridopark/ai-tetris/backend/internal/app"
	"github.com/ridopark/ai-tetris/backend/internal/config"
	"github.com/rs/zerolog"
)

func main() {
	cfg := config.Load()

	log := zerolog.New(os.Stdout).With().Timestamp().Logger()
	if cfg.Env == "development" {
		log = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	}

	// Discord notifier (anti-spam: 5 min cooldown per message key)
	discordNotifier := discord.NewNotifier(cfg.DiscordWebhookURL, log)

	eventBus := memory.NewBus()

	var aiPlayer *ai.HybridAI
	if cfg.AnthropicKey != "" {
		log.Info().Msg("using two Haiku LLM opponents (with and without thinking) plus a heuristic opponent")
		aiPlayer = ai.NewHybridAI(cfg.AnthropicKey, discordNotifier, log)
	} else {
		log.Info().Msg("no ANTHROPIC_API_KEY set, using heuristic-only AI")
		aiPlayer = ai.NewHeuristicOnly(discordNotifier, log)
	}

	gameSvc := app.NewGameService(eventBus, aiPlayer, discordNotifier, log)

	sseHandler := sse.NewHandler(eventBus, log)

	mux := http.NewServeMux()
	gameHandler := httpAdapter.NewGameHandler(gameSvc, log)
	gameHandler.Register(mux)
	sseHandler.Register(mux)

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	// Landing page visit notification
	mux.HandleFunc("POST /api/visit", func(w http.ResponseWriter, r *http.Request) {
		discordNotifier.Send(r.Context(), "visit",
			"👋 **New visitor** on AI Tetris landing page",
			discord.ColorBlue)
		w.WriteHeader(http.StatusNoContent)
	})

	handler := httpAdapter.CORSMiddleware(httpAdapter.AccessLogMiddleware(log)(mux))

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: handler,
	}

	// Notify Discord on startup
	discordNotifier.Send(context.Background(), "startup",
		"🚀 **AI Tetris server started**\nPort: "+cfg.Port,
		discord.ColorGreen)

	go func() {
		log.Info().Str("port", cfg.Port).Msg("tetris-server starting")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server failed")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	server.Shutdown(ctx)
	eventBus.Close()
}
