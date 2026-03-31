package domain

import "context"

// Event represents a domain event
type Event interface {
	EventName() string
}

// CommentAddedEvent is emitted when a user comments on a page
type CommentAddedEvent struct {
	Comment *Comment
}

func (e CommentAddedEvent) EventName() string {
	return "CommentAdded"
}

// EventBus defines the interface for publishing and subscribing to domain events
type EventBus interface {
	Publish(ctx context.Context, event Event) error
	Subscribe(eventName string, handler func(ctx context.Context, event Event) error)
}
