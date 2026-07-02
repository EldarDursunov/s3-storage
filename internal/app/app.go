package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"s3storage/internal/config"
	"s3storage/internal/logger"
	"s3storage/internal/processor"
	"s3storage/internal/storage"
	"syscall"

	"github.com/gofiber/fiber/v2"
)

func Run(ctx context.Context) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log, err := logger.NewLogger(cfg.App.LogLevel, os.Stdout)
	if err != nil {
		return fmt.Errorf("init logger: %w", err)
	}

	store, err := storage.NewStorage(ctx, cfg.S3.Endpoint, cfg.S3.AccessKey, cfg.S3.SecretKey, cfg.S3.Bucket, cfg.S3.UseSSL)
	if err != nil {
		return fmt.Errorf("init storage: %w", err)
	}

	pipeline := processor.NewImagePipeline(store, log, processor.Options(cfg.Image))
	if err := pipeline.UploadLocalDir(ctx); err != nil {
		return fmt.Errorf("upload images: %w", err)
	}

	if err := pipeline.DownloadRemoteDir(ctx); err != nil {
		return fmt.Errorf("download images: %w", err)
	}

	app := fiber.New()

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	errCh := make(chan error, 1)

	go func() {
		addr := ":" + cfg.Server.Port
		log.Infow("starting http server", "addr", addr)
		errCh <- app.Listen(addr)
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("server stopped unexpectedly: %w", err)

	case <-ctx.Done():
		log.Infow("shutdown signal received, stopping server gracefully")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()

		if err := app.ShutdownWithContext(shutdownCtx); err != nil {
			return fmt.Errorf("graceful shutdown: %w", err)
		}

		log.Infow("server stopped gracefully")
		return nil
	}
}
