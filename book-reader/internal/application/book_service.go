package application

import (
	"book-reader/internal/domain"
	"context"
	"fmt"
)

// Application service. Handles reading operations.
type BookService struct {
	repo    domain.BookRepository
	readers map[domain.Format]domain.FormatReader
}

func NewBookService(repo domain.BookRepository) *BookService {
	return &BookService{
		repo:    repo,
		readers: make(map[domain.Format]domain.FormatReader),
	}
}

// Pattern: Strategy. Dynamically adds support of new formats
func (s *BookService) RegisterReader(reader domain.FormatReader) {
	s.readers[reader.Supports()] = reader
}

func (s *BookService) ListBooks(ctx context.Context) ([]domain.Book, error) {
	return s.repo.GetAll(ctx)
}

func (s *BookService) AddBook(ctx context.Context, b *domain.Book) error {
	return s.repo.Save(ctx, b)
}

// Main Use Case
func (s *BookService) ReadBookPage(ctx context.Context, bookID string, page int) (string, int, error) {
	book, err := s.repo.GetByID(ctx, bookID)
	if err != nil {
		return "", 0, fmt.Errorf("Error while getting a book: %w", err)
	}

	reader, ok := s.readers[book.Format]
	if !ok {
		return "", 0, fmt.Errorf("%w: %s", domain.ErrUnsupportedFormat, book.Format)
	}

	return reader.ReadPage(book.Content, page)
}
