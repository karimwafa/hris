package storage

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

const MaxSelfieSizeBytes = 5 << 20 // 5 MB

// ObjectStorage abstracts file persistence (local disk for dev/on-prem or S3/MinIO).
type ObjectStorage interface {
	SaveImage(ctx context.Context, folder string, r io.Reader) (string, error)
}

// LocalStorage saves uploaded images to a local directory served or referenced by URL path.
type LocalStorage struct {
	BaseDir   string
	URLPrefix string
}

func NewLocalStorage(baseDir, urlPrefix string) (*LocalStorage, error) {
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, fmt.Errorf("create upload dir: %w", err)
	}
	return &LocalStorage{
		BaseDir:   baseDir,
		URLPrefix: strings.TrimRight(urlPrefix, "/"),
	}, nil
}

func (s *LocalStorage) SaveImage(_ context.Context, folder string, r io.Reader) (string, error) {
	limited := io.LimitReader(r, MaxSelfieSizeBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return "", fmt.Errorf("read upload: %w", err)
	}
	if len(data) == 0 {
		return "", fmt.Errorf("empty file")
	}
	if len(data) > MaxSelfieSizeBytes {
		return "", fmt.Errorf("file exceeds max size of %d bytes", MaxSelfieSizeBytes)
	}

	mimeType := http.DetectContentType(data)
	var ext string
	switch mimeType {
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	default:
		return "", fmt.Errorf("unsupported image type %q (allowed: JPEG, PNG)", mimeType)
	}

	dateDir := time.Now().Format("2006/01/02")
	relPath := filepath.Join(folder, dateDir, uuid.NewString()+ext)
	fullPath := filepath.Join(s.BaseDir, relPath)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		return "", fmt.Errorf("create target subdir: %w", err)
	}
	if err := os.WriteFile(fullPath, data, 0o644); err != nil {
		return "", fmt.Errorf("write image: %w", err)
	}
	return s.URLPrefix + "/" + filepath.ToSlash(relPath), nil
}
