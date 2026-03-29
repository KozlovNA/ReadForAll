package http

import (
	"book-reader/internal/application"
	"book-reader/internal/domain"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/google/uuid"
)

type Handler struct {
	service *application.BookService
}

func NewHandler(s *application.BookService) *Handler {
	return &Handler{service: s}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", h.index)
	mux.HandleFunc("/upload", h.upload)
	mux.HandleFunc("/read", h.read)
}

func (h *Handler) index(w http.ResponseWriter, r *http.Request) {
	books, _ := h.service.ListBooks(r.Context())

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, `<h1>Library</h1>
		<form action="/upload" method="post" enctype="multipart/form-data">
			Title: <input name="title"> Author: <input name="author">
			File: <input type="file" name="file" accept=".pdf,.fb2">
			<button> Upload </button>
		</form><hr><ul>`)
	for _, b := range books {
		fmt.Fprintf(w, "<li>%s (%s) <a href='/read?id=%s'>Read</a></li>", b.Title, b.Author, b.ID)
	}
	fmt.Fprint(w, "</ul>")
}

func (h *Handler) upload(w http.ResponseWriter, r *http.Request) {
	f, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "file error", 400)
		return
	}
	defer f.Close()
	data, _ := io.ReadAll(f)

	format, err := domain.ParseFormat(header.Filename)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	h.service.AddBook(r.Context(), &domain.Book{
		ID:      uuid.New().String(),
		Title:   r.FormValue("title"),
		Author:  r.FormValue("author"),
		Format:  format,
		Content: data,
	})
	http.Redirect(w, r, "/", 303)
}

func (h *Handler) read(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	pageStr := r.URL.Query().Get("page")
	page, _ := strconv.Atoi(pageStr)
	if page < 1 {
		page = 1
	}

	txt, totalPages, err := h.service.ReadBookPage(r.Context(), id, page)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	nav := ""
	if page > 1 {
		nav += fmt.Sprintf(`<a href="/read?id=%s&page=%d"> Back</a>`, id, page-1)
	}
	nav += fmt.Sprintf(` <b>Page %d out of %d</b>`, page, totalPages)
	if page < totalPages {
		nav += fmt.Sprintf(` <a href="/read?id=%s&page=%d"> Next</a>`, id, page+1)
	}

	fmt.Fprintf(w, `
		<div style="max-width: 800px; margin: 0 auto; font-family: sans-serif; line-height: 1.6;">
			<a href='/'> To the Library</a>
			<hr>
			<div style="text-align: center; margin: 20px 0;">%s</div>
			<hr>
			<!-- Replaced the <pre> tag here -->
			<pre style="white-space: pre-wrap; word-wrap: break-word; font-family: Georgia, serif; font-size: 18px; min-height: 1008px;">%s</pre>
			<hr>
			<div style="text-align: center; margin: 20px 0;">%s</div>
		</div>
	`, nav, txt, nav)
}
