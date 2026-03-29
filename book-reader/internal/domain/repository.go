package domain

import "context"

type BookRepository interface {
	GetByID(ctx context.Context, id string) (*Book, error)
	GetAll(ctx context.Context) ([]Book, error)
	Save(ctx context.Context, b *Book) error
}

type FormatReader interface {
	Supports() Format
	ReadPage(content []byte, pageNum int) (text string, totalPages int, err error)
}
