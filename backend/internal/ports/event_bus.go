package ports

import "github.com/ridopark/ai-tetris/backend/internal/domain"

// EventHandler processes a domain event.
type EventHandler func(event domain.Event)

// EventBus publishes and subscribes to domain events.
type EventBus interface {
	Publish(event domain.Event)
	Subscribe(eventType domain.EventType, handler EventHandler)
	Close()
}
