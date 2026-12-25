package utils

import (
	"context"
	"encoding/base64"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/yincongcyincong/MuseBot/logger"
)

type MediaItem struct {
	URL     string
	Content []byte
}

type ContentBlock struct {
	Type    string
	Content string
	Media   MediaItem
}

func isVideoURL(rawURL string) bool {
	mediaPath := rawURL
	if parsed, err := url.Parse(rawURL); err == nil {
		mediaPath = parsed.Path
	}

	switch strings.ToLower(path.Ext(mediaPath)) {
	case ".mp4", ".webm", ".mov":
		return true
	default:
		return false
	}
}

var mediaRegex = regexp.MustCompile(
	`!\[.*?\]\((.+?)\)`,
)

func ExtractContentBlocks(ctx context.Context, sourceText string, textFunc func(string) []string) []ContentBlock {
	var orderedBlocks []ContentBlock
	allMatches := mediaRegex.FindAllStringSubmatchIndex(sourceText, -1)

	lastIndex := 0

	flushText := func(text string) {
		if text != "" {
			for _, line := range textFunc(text) {
				orderedBlocks = append(orderedBlocks, ContentBlock{
					Type:    "text",
					Content: line,
				})
			}
		}
	}

	for _, match := range allMatches {
		matchStart := match[0]
		matchEnd := match[1]

		textBefore := sourceText[lastIndex:matchStart]
		flushText(textBefore)

		mediaStart := match[2]
		mediaEnd := match[3]

		var media string
		if mediaStart != -1 && mediaEnd != -1 {
			media = sourceText[mediaStart:mediaEnd]
		}

		if strings.HasPrefix(media, "http") || strings.HasPrefix(media, "file") {
			mediaType := "image"
			if isVideoURL(media) {
				mediaType = "video"
			}

			content, err := DownloadFile(media)
			if err != nil {
				logger.ErrorCtx(ctx, "download file error", "err", err)
				continue
			}

			orderedBlocks = append(orderedBlocks, ContentBlock{
				Type: mediaType,
				Media: MediaItem{
					URL:     media,
					Content: content,
				},
			})
		} else {
			tmp := strings.Split(media, "base64,")
			if len(tmp) > 1 {
				media = tmp[1]
			}

			mediaContent, err := base64.StdEncoding.DecodeString(media)
			if err != nil {
				logger.ErrorCtx(ctx, "decode base64 error", "err", err)
				continue
			}

			mediaType := "image"
			if DetectVideoMimeType(mediaContent) != "unknown" || strings.HasSuffix(media, "data:video") {
				mediaType = "video"
			}

			orderedBlocks = append(orderedBlocks, ContentBlock{
				Type: mediaType,
				Media: MediaItem{
					URL:     media,
					Content: mediaContent,
				},
			})
		}

		lastIndex = matchEnd
	}

	textAfter := sourceText[lastIndex:]
	flushText(textAfter)

	return orderedBlocks
}
