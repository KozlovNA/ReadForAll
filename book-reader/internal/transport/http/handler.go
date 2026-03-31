package http

import (
	"book-reader/internal/application"
	"book-reader/internal/domain"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

type Handler struct {
	bookService    *application.BookService
	commentService *application.CommentService
}

func NewHandler(bs *application.BookService, cs *application.CommentService) *Handler {
	return &Handler{
		bookService:    bs,
		commentService: cs,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", h.index)
	mux.HandleFunc("/upload", h.upload)
	mux.HandleFunc("/read", h.read)
	mux.HandleFunc("/comment", h.addComment)
}

func (h *Handler) index(w http.ResponseWriter, r *http.Request) {
	books, _ := h.bookService.ListBooks(r.Context())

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

	h.bookService.AddBook(r.Context(), &domain.Book{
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

	txt, totalPages, err := h.bookService.ReadBookPage(r.Context(), id, page)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	comments, _ := h.commentService.GetPageComments(r.Context(), id, page)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	nav := ""
	if page > 1 {
		nav += fmt.Sprintf(`<a href="/read?id=%s&page=%d"> Back</a>`, id, page-1)
	}
	nav += fmt.Sprintf(` <b>Page %d out of %d</b>`, page, totalPages)
	if page < totalPages {
		nav += fmt.Sprintf(` <a href="/read?id=%s&page=%d"> Next</a>`, id, page+1)
	}

	var commentsBuilder strings.Builder
	for _, c := range comments {
		commentsBuilder.WriteString(fmt.Sprintf(
			`<div style="border-bottom: 1px solid #ccc; padding: 10px 0;">
				<strong>%s</strong> <span style="font-size: 0.8em; color: gray;">%s</span>
				<p style="margin: 5px 0;">%s</p>
			</div>`, c.Username, c.CreatedAt.Format("02 Jan 15:04"), c.Text))
	}
	if len(comments) == 0 {
		commentsBuilder.WriteString("<p style='color: gray;'>No comments yet. Be the first!</p>")
	}

	commentForm := fmt.Sprintf(`
		<form action="/comment" method="POST" style="margin-top: 20px;">
			<input type="hidden" name="book_id" value="%s">
			<input type="hidden" name="page" value="%d">
			<input type="text" name="username" placeholder="Your Name" required style="width: 100%%; margin-bottom: 10px; padding: 5px;"><br>
			<textarea name="text" rows="3" placeholder="Leave a comment on this page..." required style="width: 100%%; margin-bottom: 10px; padding: 5px;"></textarea><br>
			<button type="submit" style="padding: 10px 20px;">Submit Comment</button>
		</form>
	`, id, page)

	fmt.Fprintf(w, `
		<div style="max-width: 800px; margin: 0 auto; font-family: sans-serif; line-height: 1.6;">
			<a href='/'> To the Library</a>
			<hr>
			<div style="text-align: center; margin: 20px 0;">%s</div>
			<hr>
			<pre style="white-space: pre-wrap; word-wrap: break-word; font-family: Georgia, serif; font-size: 18px; min-height: 500px;">%s</pre>
			<hr>
			<div style="text-align: center; margin: 20px 0;">%s</div>
			
			<div style="background-color: #f9f9f9; padding: 20px; border-radius: 5px; margin-top: 40px;">
				<h3>Page Comments</h3>
				%s
				%s
			</div>
		</div>
	`, nav, txt, nav, commentsBuilder.String(), commentForm)
}

func (h *Handler) addComment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", 405)
		return
	}

	bookID := r.FormValue("book_id")
	page, _ := strconv.Atoi(r.FormValue("page"))
	username := r.FormValue("username")
	text := r.FormValue("text")

	if username == "" {
		username = "Anonymous"
	}

	err := h.commentService.AddComment(r.Context(), bookID, page, "anon-id", username, text)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/read?id=%s&page=%d", bookID, page), http.StatusSeeOther)
}
