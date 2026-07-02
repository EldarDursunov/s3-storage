# s3-storage

Сервис на Go: сжимает локальные изображения, загружает в S3 (MinIO), скачивает обратно и проверяет целостность.

## Что делает

1. Читает картинки из `./images`
2. Сжимает в JPEG (resize + quality)
3. Загружает в MinIO с префиксом `uploaded/`
4. Скачивает в `./images_downloaded`
5. Проверяет size + SHA-256 (upload ↔ download)
6. Поднимает HTTP-сервер с `/health`

UI для проверки объектов — [MinIO Console](http://localhost:9001) (`minioadmin` / `minioadmin`).

## Быстрый старт

```bash
# 1. Конфиг
cp .env.example .env

# 2. MinIO
docker compose up -d

# 3. Картинки (jpg/png/webp)
mkdir -p images
# положи файлы в images/

# 4. Запуск
make run
```

## Проверка

```bash
curl http://localhost:8080/health
# {"status":"ok"}
```

- **S3 API:** http://localhost:9000
- **MinIO UI:** http://localhost:9001 → bucket `images` → prefix `uploaded/`
- **Скачанные файлы:** `./images_downloaded/`

## Make-команды

| Команда | Описание |
|---|---|
| `make run` | Запуск приложения |
| `make build` | Сборка бинарника в `bin/` |
| `make minio-up` | Поднять MinIO |
| `make minio-down` | Остановить MinIO |

## Docker (приложение)

```bash
make docker-build
make docker-run
```