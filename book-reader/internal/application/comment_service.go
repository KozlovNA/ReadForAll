package application

import (
	"book-reader/internal/domain"
	"context"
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
	comment, err := domain.NewComment(bookID, page, userID, username, text)
	if err != nil {
		return err
	}

	err = s.repo.Create(ctx, comment)
	if err != nil {
		return err
	}

	if s.eventBus != nil {
		_ = s.eventBus.Publish(ctx, domain.CommentAddedEvent{Comment: comment})
	}

	return nil
}

func (s *CommentService) GetPageComments(ctx context.Context, bookID string, page int) (
	[]domain.Comment, error) {
	return s.repo.GetByBookAndPage(ctx, bookID, page)
}
