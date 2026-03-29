package main

import (
	"book-reader/internal/application"
	"book-reader/internal/infrastructure/cache"
	"book-reader/internal/infrastructure/db"
	"book-reader/internal/infrastructure/parsers"
	transport "book-reader/internal/transport/http"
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

	_, err = conn.Exec(`CREATE TABLE IF NOT EXISTS books (
		id TEXT PRIMARY KEY, title TEXT, author TEXT, format TEXT, content BYTEA
	)`)
	if err != nil {
		log.Fatal(err)
	}
	conn.Close()

	repo, _ := db.NewPostgresBookRepository(dsn)
	svc := application.NewBookService(cache.NewCachedBookRepository(repo))
	svc.RegisterReader(&parsers.PDFReader{})
	svc.RegisterReader(&parsers.FB2Reader{})

	h := transport.NewHandler(svc)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	log.Println("Listening on :8080...")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
