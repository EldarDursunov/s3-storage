APP_NAME := s3storage
BIN := bin/$(APP_NAME)

.PHONY: run build tidy minio-up minio-down docker-build docker-run

run:
	go run ./cmd

minio-up:
	docker compose up -d

minio-down:
	docker compose down

docker-build:
	docker build -t $(APP_NAME) .

docker-run:
	docker run --rm --network host \
		-v $(PWD)/images:/app/images \
		-v $(PWD)/images_downloaded:/app/images_downloaded \
		--env-file .env \
		$(APP_NAME)
