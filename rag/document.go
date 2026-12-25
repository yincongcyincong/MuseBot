package rag

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/yincongcyincong/MuseBot/utils"
	"github.com/yincongcyincong/langchaingo/documentloaders"
)

const MaxDocTextLen = 50 * 1024

const docTruncateNotice = "\n\n...(document truncated)...\n\n"

func docExt(fileName string) string {
	return strings.ToLower(filepath.Ext(fileName))
}

type documentSource interface {
	io.Reader
	io.ReaderAt
}

var documentLoaders = map[string]func(documentSource, int64) documentloaders.Loader{
	".txt":  func(r documentSource, _ int64) documentloaders.Loader { return documentloaders.NewText(r) },
	".pdf":  func(r documentSource, size int64) documentloaders.Loader { return documentloaders.NewPDF(r, size) },
	".csv":  func(r documentSource, _ int64) documentloaders.Loader { return documentloaders.NewCSV(r) },
	".html": func(r documentSource, _ int64) documentloaders.Loader { return documentloaders.NewHTML(r) },
	".md":   func(r documentSource, _ int64) documentloaders.Loader { return documentloaders.NewText(r) },
	".docx": func(r documentSource, size int64) documentloaders.Loader {
		return officeLoader{r: r, size: size, parse: parseDocx}
	},
	".xlsx": func(r documentSource, size int64) documentloaders.Loader {
		return officeLoader{r: r, size: size, parse: parseXlsx}
	},
}

func NeedsSize(ext string) bool {
	switch ext {
	case ".pdf", ".docx", ".xlsx":
		return true
	}
	return false
}

func ParseDocument(fileName string, r io.Reader) (string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return "", fmt.Errorf("read document fail: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	ext := docExt(fileName)
	switch ext {
	case ".htm":
		ext = ".html"
	case ".markdown":
		ext = ".md"
	}
	newLoader := documentLoaders[ext]
	if newLoader == nil {
		if !utils.LooksLikeText(data) {
			return "", fmt.Errorf("unsupported document type: %s", fileName)
		}
		newLoader = documentLoaders[".txt"]
	}
	loader := newLoader(bytes.NewReader(data), int64(len(data)))
	docs, err := loader.Load(ctx)
	if err != nil {
		return "", fmt.Errorf("load document fail: %w", err)
	}

	parts := make([]string, 0, len(docs))
	for _, doc := range docs {
		if doc.PageContent != "" {
			parts = append(parts, doc.PageContent)
		}
	}

	return TruncateDocText(strings.Join(parts, "\n\n")), nil
}

func TruncateDocText(s string) string {
	if len(s) <= MaxDocTextLen {
		return s
	}

	headLen := MaxDocTextLen * 4 / 5
	tailLen := MaxDocTextLen - headLen - len(docTruncateNotice)
	for headLen > 0 && !utf8.RuneStart(s[headLen]) {
		headLen--
	}
	tailStart := len(s) - tailLen
	for tailStart < len(s) && !utf8.RuneStart(s[tailStart]) {
		tailStart++
	}
	return s[:headLen] + docTruncateNotice + s[tailStart:]
}
