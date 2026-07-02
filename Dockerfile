# build
FROM golang:1.25-alpine AS builder

WORKDIR /src
RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/s3storage ./cmd

# runtime
FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=builder /app/s3storage .

RUN mkdir -p images images_downloaded

ENV PORT=8080
EXPOSE 8080

CMD ["./s3storage"]
