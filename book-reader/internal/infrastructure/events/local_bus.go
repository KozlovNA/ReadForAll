package events

import (
	"book-reader/internal/domain"
	"context"
	"log"
	"sync"
)

type LocalEventBus struct {
	handlers map[string][]func(context.Context, domain.Event) error
	mu       sync.RWMutex
}

func NewLocalEventBus() *LocalEventBus {
	return &LocalEventBus{
		handlers: make(map[string][]func(context.Context, domain.Event) error),
	}
}

func (b *LocalEventBus) Publish(ctx context.Context, event domain.Event) error {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, handler := range b.handlers[event.EventName()] {
		if err := handler(ctx, event); err != nil {
			log.Printf("Event Handler Error for %s: %v", event.EventName(), err)
		}
	}
	return nil
}

func (b *LocalEventBus) Subscribe(eventName string, handler func(context.Context, domain.Event) error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[eventName] = append(b.handlers[eventName], handler)
}
