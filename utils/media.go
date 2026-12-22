package utils

import (
	"encoding/base64"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yincongcyincong/MuseBot/logger"
)

const MediaRootDir = "data/media"

func SanitizeChatId(chatId string) string {
	var b strings.Builder
	for _, r := range chatId {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '-':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
		if b.Len() >= 64 {
			break
		}
	}
	return b.String()
}

func MediaAbsDir() string {
	return GetAbsPath(MediaRootDir)
}

func IsMediaPath(p string) bool {
	return strings.HasPrefix(p, MediaRootDir+"/")
}

func DecodeStoredImage(v string) ([]byte, error) {
	switch {
	case strings.HasPrefix(v, "data:image/"):
		idx := strings.Index(v, "base64,")
		if idx == -1 {
			return nil, fmt.Errorf("invalid base64 image data URI")
		}
		return base64.StdEncoding.DecodeString(v[idx+7:])

	case IsMediaPath(v):
		return ReadMediaFile(v)
	}

	return DownloadFile(v)
}

func SaveMediaFile(folder, origName string, content []byte, ext string) (string, error) {
	ext = strings.TrimPrefix(strings.ToLower(ext), ".")
	base := sanitizeFileBase(origName)
	if base != "" {
		base += "_"
	}
	fileName := base + RandomFilename(ext)

	absDir := filepath.Join(MediaAbsDir(), folder)
	err := os.MkdirAll(absDir, 0755)
	if err != nil {
		return "", fmt.Errorf("mkdir media dir fail: %w", err)
	}

	absPath := filepath.Join(absDir, fileName)
	err = os.WriteFile(absPath, content, 0644)
	if err != nil {
		return "", fmt.Errorf("write media file fail: %w", err)
	}

	return MediaRootDir + "/" + folder + "/" + fileName, nil
}

func sanitizeFileBase(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	var b strings.Builder
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			b.WriteRune(r)
		}
		if b.Len() >= 64 {
			break
		}
	}
	return b.String()
}

func ReadMediaFile(relPath string) ([]byte, error) {
	if !IsMediaPath(relPath) || strings.Contains(relPath, "..") {
		return nil, fmt.Errorf("invalid media path: %s", relPath)
	}
	return os.ReadFile(GetAbsPath(relPath))
}

func StartMediaRetention(days int) {
	if days <= 0 {
		return
	}

	go func() {
		RunMediaRetention(days)
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			RunMediaRetention(days)
		}
	}()
}

func RunMediaRetention(days int) {
	if days <= 0 {
		return
	}
	if _, err := os.Stat(MediaAbsDir()); err != nil {
		return
	}

	cutoff := time.Now().AddDate(0, 0, -days)
	var folders []string

	err := filepath.WalkDir(MediaAbsDir(), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != MediaAbsDir() {
				folders = append(folders, path)
			}
			return nil
		}

		info, err := d.Info()
		if err != nil {
			logger.Warn("get media file info fail", "file", path, "err", err)
			return nil
		}
		if info.ModTime().Before(cutoff) {
			if err := os.Remove(path); err != nil {
				logger.Warn("remove expired media file fail", "file", path, "err", err)
			}
		}
		return nil
	})
	if err != nil {
		logger.Warn("walk media dir fail", "err", err)
		return
	}

	for i := len(folders) - 1; i >= 0; i-- {
		entries, err := os.ReadDir(folders[i])
		if err == nil && len(entries) == 0 {
			_ = os.Remove(folders[i])
		}
	}
}
