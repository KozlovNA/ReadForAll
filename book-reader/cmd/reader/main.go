package main

import (
	"book-reader/internal/application"
	"book-reader/internal/domain"
	"book-reader/internal/infrastructure/cache"
	"book-reader/internal/infrastructure/db"
	"book-reader/internal/infrastructure/events"
	"book-reader/internal/infrastructure/parsers"
	transport "book-reader/internal/transport/http"
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"

	_ "github.com/lib/pq"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://user:password@localhost:5432/reader_db?sslmode=disable"
	}

	conn, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	// Perform DB Migrations
	_, err = conn.Exec(`
		CREATE TABLE IF NOT EXISTS books (
			id TEXT PRIMARY KEY, title TEXT, author TEXT, format TEXT, content BYTEA
		);
		CREATE TABLE IF NOT EXISTS comments (
			id TEXT PRIMARY KEY, 
			book_id TEXT, 
			page_num INT, 
			user_id TEXT, 
			username TEXT, 
			text TEXT, 
			created_at TIMESTAMP
		);
	`)
	if err != nil {
		log.Fatal(err)
	}

	// 1. Infrastructure (Event Bus, Repositories)
	eventBus := events.NewLocalEventBus()

	bookRepo, _ := db.NewPostgresBookRepository(dsn)
	cachedBookRepo := cache.NewCachedBookRepository(bookRepo)
	commentRepo := db.NewPostgresCommentRepository(conn)

	// Subscribe to DDD Policies (e.g. Logging that a comment was made)
	eventBus.Subscribe("CommentAdded", func(ctx context.Context, e domain.Event) error {
		commentEvent := e.(domain.CommentAddedEvent)
		log.Printf("[EVENT] User %s added a comment to Book %s, Page %d",
			commentEvent.Comment.Username,
			commentEvent.Comment.BookID,
			commentEvent.Comment.PageNum)
		return nil
	})

	// 2. Application Services
	bookSvc := application.NewBookService(cachedBookRepo)
	bookSvc.RegisterReader(&parsers.PDFReader{})
	bookSvc.RegisterReader(&parsers.FB2Reader{})

	commentSvc := application.NewCommentService(commentRepo, eventBus)

	// 3. Interface Adapters (HTTP)
	h := transport.NewHandler(bookSvc, commentSvc)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	log.Println("Listening on :8080...")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
