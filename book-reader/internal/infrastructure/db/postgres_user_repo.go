package db

import (
	"book-reader/internal/domain"
	"context"
	"database/sql"
)

type PostgresCommentRepository struct {
	db *sql.DB
}

func NewPostgresCommentRepository(db *sql.DB) *PostgresCommentRepository {
	return &PostgresCommentRepository{db: db}
}

func (r *PostgresCommentRepository) Create(ctx context.Context, c *domain.Comment) error {
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO comments (id, book_id, page_num, user_id, username, text, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)",
		c.ID, c.BookID, c.PageNum, c.UserID, c.Username, c.Text, c.CreatedAt)
	return err
}

func (r *PostgresCommentRepository) GetByBookAndPage(ctx context.Context, bookID string, page int) ([]domain.Comment, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT id, book_id, page_num, user_id, username, text, created_at FROM comments WHERE book_id = $1 AND page_num = $2 ORDER BY created_at ASC",
		bookID, page)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []domain.Comment
	for rows.Next() {
		var c domain.Comment
		if err := rows.Scan(&c.ID, &c.BookID, &c.PageNum, &c.UserID, &c.Username, &c.Text, &c.CreatedAt); err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, nil
}
