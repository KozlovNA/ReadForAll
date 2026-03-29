package parsers

import (
	"book-reader/internal/domain"
	"bytes"
	"encoding/xml"
	"strings"
	"unicode"
)

type FB2Reader struct{}

func (f *FB2Reader) Supports() domain.Format { return domain.FormatFB2 }

func (f *FB2Reader) ReadPage(content []byte, pageNum int) (string, int, error) {
	decoder := xml.NewDecoder(bytes.NewReader(content))
	var textBuilder strings.Builder

	inBody := false

	for {
		t, err := decoder.Token()
		if err != nil {
			break
		}

		switch se := t.(type) {
		case xml.StartElement:
			if se.Name.Local == "body" {
				inBody = false
			}
		case xml.EndElement:
			if se.Name.Local == "body" {
				inBody = false
			}
			if inBody && (se.Name.Local == "p" || se.Name.Local == "v" || se.Name.Local == "title") {
				textBuilder.WriteString("\n\n")
			}
		case xml.CharData:
			if inBody {
				textBuilder.Write(se)
			}
		}
	}

	fullText := strings.TrimSpace(textBuilder.String())
	if fullText == "" {
		return "Book empty", 1, nil
	}

	pages := smartSplit(fullText, 3000)
	totalPages := len(pages)

	if pageNum < 1 {
		pageNum = 1
	}
	if pageNum > totalPages {
		pageNum = totalPages
	}

	return pages[pageNum-1], totalPages, nil
}

func smartSplit(text string, chunkSize int) []string {
	var pages []string
	runes := []rune(text)
	n := len(runes)
	start := 0

	for start < n {
		end := start + chunkSize
		if end >= n {
			pages = append(pages, string(runes[start:]))
			break
		}

		actualEnd := end
		foundBreak := false
		for i := end; i > start+(chunkSize/2); i-- {
			if unicode.IsSpace(runes[i]) {
				actualEnd = i
				foundBreak = true
				break
			}
		}

		if !foundBreak {
			actualEnd = end
		}

		pages = append(pages, strings.TrimSpace(string(runes[start:actualEnd])))
		start = actualEnd
	}

	return pages
}
