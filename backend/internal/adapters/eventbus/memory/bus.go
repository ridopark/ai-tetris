package memory

import (
	"sync"

	"github.com/ridopark/ai-tetris/backend/internal/domain"
	"github.com/ridopark/ai-tetris/backend/internal/ports"
)

type Bus struct {
	mu       sync.RWMutex
	handlers map[domain.EventType][]ports.EventHandler
}

func NewBus() *Bus {
	return &Bus{
		handlers: make(map[domain.EventType][]ports.EventHandler),
	}
}

func (b *Bus) Publish(event domain.Event) {
	b.mu.RLock()
	handlers := b.handlers[event.Type]
	b.mu.RUnlock()
	for _, h := range handlers {
		h(event)
	}
}

func (b *Bus) Subscribe(eventType domain.EventType, handler ports.EventHandler) {
	b.mu.Lock()
	b.handlers[eventType] = append(b.handlers[eventType], handler)
	b.mu.Unlock()
}

func (b *Bus) Close() {
	b.mu.Lock()
	b.handlers = make(map[domain.EventType][]ports.EventHandler)
	b.mu.Unlock()
}
