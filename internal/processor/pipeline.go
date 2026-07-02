package processor

import (
	"go.uber.org/zap"
)

type objectChecksum struct {
	Size   int64
	SHA256 string
}

type ImagePipeline struct {
	objectStore  ObjectStorage
	log          *zap.SugaredLogger
	opts         Options
	putChecksums map[string]objectChecksum // key -> checksum после upload
}

func NewImagePipeline(objectStore ObjectStorage, log *zap.SugaredLogger, opts Options) *ImagePipeline {
	return &ImagePipeline{
		objectStore:  objectStore,
		log:          log,
		opts:         opts,
		putChecksums: make(map[string]objectChecksum),
	}
}
