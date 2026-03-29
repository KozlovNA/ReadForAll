package parsers

import (
	"book-reader/internal/domain"
	"bytes"
	"encoding/xml"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/net/html/charset"
)

type FB2Reader struct{}

func (f *FB2Reader) Supports() domain.Format { return domain.FormatFB2 }

func (f *FB2Reader) ReadPage(content []byte, pageNum int) (string, int, error) {
	decoder := xml.NewDecoder(bytes.NewReader(content))
	decoder.CharsetReader = charset.NewReaderLabel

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
				inBody = true
			} else if inBody && se.Name.Local == "empty-line" {
				textBuilder.WriteString("\n")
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
				s := string(se)
				s = strings.ReplaceAll(s, "\n", " ")
				s = strings.ReplaceAll(s, "\r", " ")
				s = strings.ReplaceAll(s, "\t", " ")
				textBuilder.WriteString(s)
			}
		}
	}

	fullText := textBuilder.String()

	reSpaces := regexp.MustCompile(` {2,}`)
	fullText = reSpaces.ReplaceAllString(fullText, " ")

	fullText = strings.ReplaceAll(fullText, "\n ", "\n")
	fullText = strings.ReplaceAll(fullText, " \n", "\n")

	fullText = strings.TrimSpace(fullText)
	if fullText == "" {
		return "Book empty", 1, nil
	}

	pages := paginateByVisualLines(fullText, 35, 80)
	totalPages := len(pages)

	if pageNum < 1 {
		pageNum = 1
	}
	if pageNum > totalPages {
		pageNum = totalPages
	}

	return pages[pageNum-1], totalPages, nil
}

func paginateByVisualLines(text string, linesPerPage int, charsPerLine int) []string {
	if text == "" {
		return []string{""}
	}

	var lines []string
	paragraphs := strings.Split(text, "\n")

	for _, p := range paragraphs {
		if p == "" {
			lines = append(lines, "")
			continue
		}

		runes := []rune(p)
		for len(runes) > 0 {
			if len(runes) <= charsPerLine {
				lines = append(lines, string(runes))
				break
			}

			breakPoint := -1
			for i := charsPerLine; i >= 0; i-- {
				if i < len(runes) && unicode.IsSpace(runes[i]) {
					breakPoint = i
					break
				}
			}

			if breakPoint == -1 {
				lines = append(lines, string(runes[:charsPerLine]))
				runes = runes[charsPerLine:]
			} else {
				lines = append(lines, string(runes[:breakPoint]))
				runes = runes[breakPoint+1:] // +1 to skip the space itself
			}
		}
	}

	var pages []string
	for i := 0; i < len(lines); i += linesPerPage {
		end := i + linesPerPage
		if end > len(lines) {
			end = len(lines)
		}

		pageContent := strings.Join(lines[i:end], "\n")
		pages = append(pages, pageContent)
	}

	return pages
}
