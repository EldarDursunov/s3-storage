package config

import (
	"fmt"
	"os"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	Server ServerConfig
	App    AppConfig
	S3     S3Config
	Image  ImageConfig
}

type AppConfig struct {
	AppName     string `env:"APP_NAME" envDefault:"s3_storage"`
	Environment string `env:"APP_ENV" envDefault:"local"`
	LogLevel    string `env:"LOG_LEVEL" envDefault:"info"`
}

type ServerConfig struct {
	Port            string        `env:"PORT" envDefault:"8080"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"5s"`
}

type S3Config struct {
	Endpoint  string `env:"S3_ENDPOINT" envDefault:"localhost:9000"`
	AccessKey string `env:"S3_ACCESS_KEY"`
	SecretKey string `env:"S3_SECRET_KEY"`
	Bucket    string `env:"S3_BUCKET" envDefault:"images"`
	UseSSL    bool   `env:"S3_USE_SSL" envDefault:"false"`
}

type ImageConfig struct {
	SourceDir   string `env:"IMAGE_SOURCE_DIR" envDefault:"./images"`
	DownloadDir string `env:"IMAGE_DOWNLOAD_DIR" envDefault:"./images_downloaded"`
	Prefix      string `env:"IMAGE_S3_PREFIX" envDefault:"uploaded/"`
	MaxSide     int    `env:"IMAGE_MAX_SIDE" envDefault:"1280"`
	Quality     int    `env:"IMAGE_QUALITY" envDefault:"80"`
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("load env config: %w", err)
	}

	var cfg Config

	if err := env.Parse(&cfg); err != nil {
		return nil, fmt.Errorf("parse env config: %w", err)
	}

	return &cfg, nil
}
