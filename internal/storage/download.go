package storage

import (
	"context"
	"fmt"
	"io"
	"s3storage/internal/domain"

	"github.com/minio/minio-go/v7"
)

func (s *Storage) ListObjects(ctx context.Context, prefix string) ([]domain.ObjectMeta, error) {
	ch := s.client.ListObjects(ctx, s.bucket, minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: true,
	})

	out := make([]domain.ObjectMeta, 0, 32)

	for obj := range ch {
		if obj.Err != nil {
			return nil, fmt.Errorf("list objects: %w", obj.Err)
		}

		out = append(out, domain.ObjectMeta{
			Key:  obj.Key,
			Size: obj.Size,
		})
	}

	return out, nil
}

func (s *Storage) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	obj, err := s.client.GetObject(ctx, s.bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("get object %q: %w", key, err)
	}

	if _, err := obj.Stat(); err != nil {
		_ = obj.Close()
		return nil, fmt.Errorf("stat object %q: %w", key, err)
	}

	return obj, nil
}
