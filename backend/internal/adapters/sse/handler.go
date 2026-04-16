package sse

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/ridopark/ai-tetris/backend/internal/domain"
	"github.com/ridopark/ai-tetris/backend/internal/ports"
	"github.com/rs/zerolog"
)

type client struct {
	gameID string
	ch     chan domain.Event
}

type Handler struct {
	eventBus ports.EventBus
	clients  map[*client]struct{}
	mu       sync.RWMutex
	log      zerolog.Logger
}

func NewHandler(eventBus ports.EventBus, log zerolog.Logger) *Handler {
	h := &Handler{
		eventBus: eventBus,
		clients:  make(map[*client]struct{}),
		log:      log.With().Str("component", "sse").Logger(),
	}

	// Subscribe to all game event types
	for _, eventType := range []domain.EventType{
		domain.EventGameCreated,
		domain.EventGameStarted,
		domain.EventGameTick,
		domain.EventPieceLocked,
		domain.EventLinesCleared,
		domain.EventGarbageSent,
		domain.EventGameOver,
	} {
		et := eventType
		eventBus.Subscribe(et, func(event domain.Event) {
			h.broadcast(event)
		})
	}

	return h
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/events", h.serveSSE)
}

func (h *Handler) serveSSE(w http.ResponseWriter, r *http.Request) {
	gameID := r.URL.Query().Get("gameId")
	if gameID == "" {
		http.Error(w, "gameId query param required", http.StatusBadRequest)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	c := &client{
		gameID: gameID,
		ch:     make(chan domain.Event, 64),
	}

	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()

	h.log.Debug().Str("gameId", gameID).Msg("SSE client connected")

	defer func() {
		h.mu.Lock()
		delete(h.clients, c)
		h.mu.Unlock()
		h.log.Debug().Str("gameId", gameID).Msg("SSE client disconnected")
	}()

	for {
		select {
		case <-r.Context().Done():
			return
		case event := <-c.ch:
			data, err := json.Marshal(event.Payload)
			if err != nil {
				h.log.Error().Err(err).Msg("failed to marshal SSE event")
				continue
			}
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event.Type, data)
			flusher.Flush()
		}
	}
}

func (h *Handler) broadcast(event domain.Event) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		if c.gameID == event.GameID {
			select {
			case c.ch <- event:
			default:
				// Drop event for slow clients
			}
		}
	}
}
