package main

import (
	"context"
	"log"
	"s3storage/internal/app"
)

func main() {
	ctx := context.Background()

	if err := app.Run(ctx); err != nil {
		log.Fatalf("start app error: %v", err)
	}
}
