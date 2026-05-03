package service

import (
	"billiard-server/internal/net/httpx"
	"crypto/rand"
	"encoding/hex"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"path/filepath"
)

type UploadService struct {
	baseDir   string
	urlPrefix string
	maxSize   int64
}

func NewUploadService(baseDir, urlPrefix string, maxSize int64) *UploadService {
	return &UploadService{
		baseDir:   baseDir,
		urlPrefix: urlPrefix,
		maxSize:   maxSize,
	}
}

var allowedUploadCategories = map[string]struct{}{
	"announcements":   {},
	"advertisements":  {},
	"users":           {},
	"clubs":           {},
	"tournaments":     {},
}

var allowedImageMimes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

func (s *UploadService) SaveImage(category string, fh *multipart.FileHeader) (string, error) {
	if _, ok := allowedUploadCategories[category]; !ok {
		return "", httpx.ErrBadRequest("invalid upload category")
	}

	if fh.Size > s.maxSize {
		return "", httpx.ErrBadRequest("file too large")
	}

	src, err := fh.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	header := make([]byte, 512)
	n, err := io.ReadFull(src, header)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return "", err
	}

	mime := http.DetectContentType(header[:n])

	ext, ok := allowedImageMimes[mime]
	if !ok {
		return "", httpx.ErrBadRequest("unsupported image type")
	}

	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return "", err
	}

	dirAbs := filepath.Join(s.baseDir, category)
	if err := os.MkdirAll(dirAbs, 0o755); err != nil {
		return "", err
	}

	name, err := randomName()
	if err != nil {
		return "", err
	}

	filename := name + ext
	dstPath := filepath.Join(dirAbs, filename)

	dst, err := os.Create(dstPath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		os.Remove(dstPath)
		return "", err
	}

	return path.Join(s.urlPrefix, category, filename), nil
}

func randomName() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
