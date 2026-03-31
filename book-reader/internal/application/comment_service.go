package application

import (
	"book-reader/internal/domain"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

type CommentService struct {
	repo domain.CommentRepository
}

func NewCommentService(repo domain.CommentRepository) *CommentService {
	return &CommentService{repo: repo}
}

func (s *CommentService) AddComment(ctx context.Context, bookID string, page int, userID, username, text string) error {
	if text == "" {
		return errors.New("комментарий не может быть пустым")
	}

	comment := &domain.Comment{
		ID:        uuid.New().String(),
		BookID:    bookID,
		PageNum:   page,
		UserID:    userID,
		Username:  username,
		Text:      text,
		CreatedAt: time.Now(),
	}

	return s.repo.Create(ctx, comment)
}

func (s *CommentService) GetPageComments(ctx context.Context, bookID string, page int) ([]domain.Comment, error) {
	return s.repo.GetByBookAndPage(ctx, bookID, page)
}
