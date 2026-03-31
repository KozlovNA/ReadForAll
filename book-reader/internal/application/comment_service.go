package application

import (
	"book-reader/internal/domain"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

type CommentService struct {
	repo     domain.CommentRepository
	eventBus domain.EventBus
}

func NewCommentService(repo domain.CommentRepository, eventBus domain.EventBus) *CommentService {
	return &CommentService{
		repo:     repo,
		eventBus: eventBus,
	}
}

func (s *CommentService) AddComment(ctx context.Context, bookID string, page int, userID, username, text string) error {
	if text == "" {
		return errors.New("комментарий не может быть пустым") // comment cannot be empty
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

	err := s.repo.Create(ctx, comment)
	if err != nil {
		return err
	}

	if s.eventBus != nil {
		_ = s.eventBus.Publish(ctx, domain.CommentAddedEvent{Comment: comment})
	}

	return nil
}

func (s *CommentService) GetPageComments(ctx context.Context, bookID string, page int) ([]domain.Comment, error) {
	return s.repo.GetByBookAndPage(ctx, bookID, page)
}
