package processor

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"s3storage/internal/domain"
)

func (p *ImagePipeline) DownloadRemoteDir(ctx context.Context) error {
	if err := os.MkdirAll(p.opts.DownloadDir, 0o755); err != nil {
		return fmt.Errorf("mkdir %q: %w", p.opts.DownloadDir, err)
	}

	objects, err := p.objectStore.ListObjects(ctx, p.opts.Prefix)
	if err != nil {
		return fmt.Errorf("list objects: %w", err)
	}

	if len(objects) == 0 {
		p.log.Infow("no objects found", "prefix", p.opts.Prefix)
		return nil
	}

	for _, obj := range objects {
		if _, ok := p.putChecksums[obj.Key]; !ok {
			p.log.Warnw("skip object not from current upload", "key", obj.Key)
			continue
		}
		if err := p.downloadRemoteObject(ctx, obj); err != nil {
			p.log.Errorw("skip download", "key", obj.Key, "error", err)
			continue
		}
	}

	return nil
}

func (p *ImagePipeline) downloadRemoteObject(ctx context.Context, obj domain.ObjectMeta) error {
	rc, err := p.objectStore.Download(ctx, obj.Key)
	if err != nil {
		return err
	}
	defer rc.Close()

	fileName := filepath.Base(obj.Key)
	dstPath := filepath.Join(p.opts.DownloadDir, fileName)

	dst, err := os.Create(dstPath)
	if err != nil {
		return fmt.Errorf("create %q: %w", dstPath, err)
	}
	defer dst.Close()

	hStream := sha256.New()
	tee := io.TeeReader(rc, hStream)

	written, err := io.Copy(dst, tee)
	if err != nil {
		return fmt.Errorf("copy %q: %w", obj.Key, err)
	}

	downloadHash := hex.EncodeToString(hStream.Sum(nil))

	if written != obj.Size {
		return fmt.Errorf("size mismatch key=%q s3=%d written=%d", obj.Key, obj.Size, written)
	}

	expected, ok := p.putChecksums[obj.Key]
	if !ok {
		return fmt.Errorf("no upload hash for key=%q", obj.Key)
	}
	if downloadHash != expected.SHA256 {
		return fmt.Errorf("hash mismatch key=%q upload=%s download=%s", obj.Key, expected.SHA256, downloadHash)
	}

	p.log.Infow("downloaded and verified",
		"key", obj.Key,
		"file", dstPath,
		"size", written,
		"sha256", downloadHash,
	)
	return nil
}
