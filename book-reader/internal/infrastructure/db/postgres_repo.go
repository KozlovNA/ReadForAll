package db

import (
	"book-reader/internal/domain"
	"context"
	"database/sql"

	_ "github.com/lib/pq"
)

type PostgresBookRepository struct {
	db *sql.DB
}

func NewPostgresBookRepository(connStr string) (*PostgresBookRepository, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	return &PostgresBookRepository{db: db}, nil
}

func (r *PostgresBookRepository) GetByID(ctx context.Context, id string) (*domain.Book, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, title, author, format, content FROM books WHERE id = $1", id)
	var b domain.Book
	err := row.Scan(&b.ID, &b.Title, &b.Author, &b.Format, &b.Content)
	if err == sql.ErrNoRows {
		return nil, domain.ErrBookNotFound
	}
	return &b, err
}

func (r *PostgresBookRepository) Save(ctx context.Context, b *domain.Book) error {
	_, err := r.db.ExecContext(ctx, "INSERT INTO books (id, title, author, format, content) VALUES ($1, $2, $3, $4, $5)", b.ID, b.Title, b.Author, b.Format, b.Content)
	return err
}

func (r *PostgresBookRepository) GetAll(ctx context.Context) ([]domain.Book, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, title, author, format FROM books")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var books []domain.Book
	for rows.Next() {
		var b domain.Book
		rows.Scan(&b.ID, &b.Title, &b.Author, &b.Format)
		books = append(books, b)
	}
	return books, nil
}
