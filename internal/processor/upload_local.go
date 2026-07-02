package processor

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"s3storage/internal/domain"
	"strings"
)

type ObjectStorage interface {
	Upload(ctx context.Context, key string, r io.Reader, size int64, contentType string) error
	ListObjects(ctx context.Context, prefix string) ([]domain.ObjectMeta, error)
	Download(ctx context.Context, key string) (io.ReadCloser, error)
}

func (p *ImagePipeline) UploadLocalDir(ctx context.Context) error {
	entries, err := os.ReadDir(p.opts.SourceDir)
	if err != nil {
		return fmt.Errorf("read dir %q: %w", p.opts.SourceDir, err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
			continue
		}

		srcPath := filepath.Join(p.opts.SourceDir, entry.Name())

		if err := p.uploadLocalFile(ctx, srcPath, entry.Name()); err != nil {
			p.log.Errorw("skip image", "file", entry.Name(), "error", err)
			continue
		}

		p.log.Infow("uploaded", "file", entry.Name())
	}

	return nil
}

func (p *ImagePipeline) uploadLocalFile(ctx context.Context, srcPath, name string) error {
	f, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	defer f.Close()

	var buf bytes.Buffer
	if err := Compress(f, &buf, p.opts.MaxSide, p.opts.Quality); err != nil {
		return fmt.Errorf("compress: %w", err)
	}

	base := strings.TrimSuffix(name, filepath.Ext(name))
	key := fmt.Sprintf("%s%s.jpg", p.opts.Prefix, base)

	data := buf.Bytes()
	hash := sha256.Sum256(data)

	if err := p.objectStore.Upload(ctx, key, bytes.NewReader(data), int64(len(data)), "image/jpeg"); err != nil {
		return fmt.Errorf("upload: %w", err)
	}

	p.putChecksums[key] = objectChecksum{
		Size:   int64(len(data)),
		SHA256: hex.EncodeToString(hash[:]),
	}

	return nil
}
