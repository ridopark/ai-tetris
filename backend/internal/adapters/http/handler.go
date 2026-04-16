package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/ridopark/ai-tetris/backend/internal/app"
	"github.com/ridopark/ai-tetris/backend/internal/domain"
	"github.com/rs/zerolog"
)

type GameHandler struct {
	svc *app.GameService
	log zerolog.Logger
}

func NewGameHandler(svc *app.GameService, log zerolog.Logger) *GameHandler {
	return &GameHandler{
		svc: svc,
		log: log.With().Str("component", "http-handler").Logger(),
	}
}

func (h *GameHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/game/new", h.createGame)
	mux.HandleFunc("POST /api/game/{id}/start", h.startGame)
	mux.HandleFunc("POST /api/game/{id}/move", h.processMove)
	mux.HandleFunc("GET /api/game/{id}/state", h.getState)
}

func (h *GameHandler) createGame(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Difficulty int `json:"difficulty"`
	}
	body.Difficulty = 7 // default
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil && r.ContentLength > 0 {
		h.log.Debug().Err(err).Msg("invalid create game body, using defaults")
	}
	gameID := h.svc.CreateGame(body.Difficulty)
	writeJSON(w, http.StatusCreated, map[string]string{"gameId": gameID})
}

func (h *GameHandler) startGame(w http.ResponseWriter, r *http.Request) {
	gameID := r.PathValue("id")
	if err := h.svc.StartGame(gameID); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "started"})
}

func (h *GameHandler) processMove(w http.ResponseWriter, r *http.Request) {
	gameID := r.PathValue("id")

	var body struct {
		Action string `json:"action"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid body"})
		return
	}

	action, ok := domain.ActionNames[strings.TrimSpace(body.Action)]
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown action"})
		return
	}

	if err := h.svc.ProcessMove(gameID, action); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *GameHandler) getState(w http.ResponseWriter, r *http.Request) {
	gameID := r.PathValue("id")
	state, err := h.svc.GetState(gameID)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
