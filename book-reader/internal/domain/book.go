package domain

import (
	"errors"
	"path/filepath"
	"strings"
)

type Format string

const (
	FormatPDF  Format = "pdf"
	FormatEPUB Format = "epub"
	FormatFB2  Format = "fb2"
)

var ErrUnsupportedFormat = errors.New("Unsupported book format")
var ErrBookNotFound = errors.New("Book not found")

type Book struct {
	ID      string
	Title   string
	Author  string
	Format  Format
	Content []byte
}

func ParseFormat(filename string) (Format, error) {
	extMap := map[string]Format{
		".pdf": FormatPDF,
		".fb2": FormatFB2,
	}

	ext := strings.ToLower(filepath.Ext(filename))
	format, ok := extMap[ext]
	if !ok {
		return "", ErrUnsupportedFormat
	}
	return format, nil
}
