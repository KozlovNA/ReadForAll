package domain

import (
	"context"
	"time"
)

type Comment struct {
	ID        string
	BookID    string
	PageNum   int
	UserID    string
	Username  string
	Text      string
	CreatedAt time.Time
}

type CommentRepository interface {
	Create(ctx context.Context, c *Comment) error
	GetByBookAndPage(ctx context.Context, bookID string, page int) ([]Comment, error)
}
