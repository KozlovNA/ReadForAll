package domain

import "context"

type Event interface {
	EventName() string
}

type CommentAddedEvent struct {
	Comment *Comment
}

func (e CommentAddedEvent) EventName() string {
	return "CommentAdded"
}

type EventBus interface {
	Publish(ctx context.Context, event Event) error
	Subscribe(eventName string, handler func(ctx context.Context, event Event) error)
}
