package store

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type LocalFileStore struct {
	DocsDir string
}

func NewLocalFileStore(docsDir string) *LocalFileStore {
	return &LocalFileStore{DocsDir: docsDir}
}

func (s *LocalFileStore) Save(ctx context.Context, fileHeader *multipart.FileHeader) (string, error) {
	if fileHeader == nil {
		return "", fmt.Errorf("file is required")
	}
	if strings.TrimSpace(fileHeader.Filename) == "" {
		return "", fmt.Errorf("filename is required")
	}
	if strings.TrimSpace(s.DocsDir) == "" {
		return "", fmt.Errorf("docs dir is required")
	}

	if err := os.MkdirAll(s.DocsDir, 0o755); err != nil {
		return "", err
	}

	select {
	case <-ctx.Done():
		return "", ctx.Err()
	default:
	}

	file, err := fileHeader.Open()
	if err != nil {
		return "", err
	}
	defer file.Close()

	baseName := filepath.Base(fileHeader.Filename)
	ext := strings.ToLower(filepath.Ext(baseName))
	nameOnly := strings.TrimSpace(strings.TrimSuffix(baseName, ext))
	if nameOnly == "" {
		nameOnly = "document"
	}

	safeName := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' {
			return r
		}
		return '_'
	}, nameOnly)

	target := filepath.Join(s.DocsDir, fmt.Sprintf("%s_%d%s", safeName, time.Now().UnixNano(), ext))
	tmp := target + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	success := false
	defer func() {
		_ = out.Close()
		if !success {
			_ = os.Remove(tmp)
		}
	}()

	if _, err := io.Copy(out, file); err != nil {
		return "", err
	}
	if err := out.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, target); err != nil {
		return "", err
	}
	success = true

	return target, nil
}

func (s *LocalFileStore) Delete(ctx context.Context, path string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}

	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
