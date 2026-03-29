package parsers

import (
	"book-reader/internal/domain"
	"bytes"
	"fmt"

	"github.com/ledongthuc/pdf"
)

type PDFReader struct{}

func (p *PDFReader) Supports() domain.Format {
	return domain.FormatPDF
}

func (p *PDFReader) ReadPage(content []byte, pageNum int) (string, int, error) {
	if len(content) == 0 {
		return "", 0, fmt.Errorf("Empty Content")
	}

	r, err := pdf.NewReader(bytes.NewReader(content), int64(len(content)))
	if err != nil {
		return "", 0, err
	}

	totalPages := r.NumPage()
	if totalPages == 0 {
		return "Empty document", 1, nil
	}

	if pageNum < 1 {
		pageNum = 1
	}
	if pageNum > totalPages {
		pageNum = totalPages
	}

	page := r.Page(pageNum)
	if page.V.IsNull() {
		return "", totalPages, fmt.Errorf("Page not found")
	}

	text, err := page.GetPlainText(nil)
	if err != nil {
		return "", totalPages, err
	}

	return text, totalPages, nil
}
