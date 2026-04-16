package discord

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

type Notifier struct {
	webhookURL string
	client     *http.Client
	log        zerolog.Logger

	// Anti-spam: track last notification per event key
	mu       sync.Mutex
	lastSent map[string]time.Time
	cooldown time.Duration
}

func NewNotifier(webhookURL string, log zerolog.Logger) *Notifier {
	return &Notifier{
		webhookURL: webhookURL,
		client:     &http.Client{Timeout: 10 * time.Second},
		log:        log.With().Str("component", "discord").Logger(),
		lastSent:   make(map[string]time.Time),
		cooldown:   5 * time.Minute, // Don't repeat same message within 5 min
	}
}

type embed struct {
	Description string      `json:"description"`
	Color       int         `json:"color"`
	Footer      *footer     `json:"footer,omitempty"`
}

type footer struct {
	Text string `json:"text"`
}

type payload struct {
	Embeds []embed `json:"embeds"`
}

// Send sends a Discord notification if the same key hasn't been sent recently.
func (n *Notifier) Send(ctx context.Context, key, message string, color int) {
	if n.webhookURL == "" {
		return
	}

	n.mu.Lock()
	if last, ok := n.lastSent[key]; ok && time.Since(last) < n.cooldown {
		n.mu.Unlock()
		return
	}
	n.lastSent[key] = time.Now()
	n.mu.Unlock()

	p := payload{
		Embeds: []embed{
			{
				Description: message,
				Color:       color,
				Footer:      &footer{Text: fmt.Sprintf("ai-tetris • %s", time.Now().Format("15:04:05"))},
			},
		},
	}

	body, err := json.Marshal(p)
	if err != nil {
		n.log.Error().Err(err).Msg("marshal failed")
		return
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.webhookURL, bytes.NewReader(body))
	if err != nil {
		n.log.Error().Err(err).Msg("create request failed")
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.client.Do(req)
	if err != nil {
		n.log.Error().Err(err).Msg("webhook call failed")
		return
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		n.log.Warn().Int("status", resp.StatusCode).Msg("webhook returned non-OK")
	}
}

// Color constants
const (
	ColorRed    = 0xe74c3c
	ColorGreen  = 0x2ecc71
	ColorYellow = 0xf39c12
	ColorBlue   = 0x3498db
)
