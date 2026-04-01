package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrEmptyComment = errors.New("Comment must contain something.")

type Comment struct {
	ID        string
	BookID    string
	PageNum   int
	UserID    string
	Username  string
	Text      string
	CreatedAt time.Time
}

// Domain Factory
func NewComment(bookID string, pageNum int, userID, username, text string) (*Comment, error) {
	if text == "" {
		return nil, ErrEmptyComment
	}
	if username == "" {
		username = "Anonymous"
	}

	return &Comment{
		ID:        uuid.New().String(),
		BookID:    bookID,
		PageNum:   pageNum,
		UserID:    userID,
		Username:  username,
		Text:      text,
		CreatedAt: time.Now(),
	}, nil
}

type CommentRepository interface {
	Create(ctx context.Context, c *Comment) error
	GetByBookAndPage(ctx context.Context, bookID string, page int) ([]Comment, error)
}
