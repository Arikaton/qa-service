# ---------- build stage ----------
FROM golang:1.23-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates

# установим goose
RUN go install github.com/pressly/goose/v3/cmd/goose@v3.25.0

COPY go.mod .
COPY go.sum .
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o qa-service ./cmd/api

# ---------- final image ----------
FROM alpine:3.19

WORKDIR /app

RUN apk add --no-cache ca-certificates

ENV DATABASE_URL=""
ENV HTTP_ADDR=":8080"

COPY --from=builder /app/qa-service .
COPY --from=builder /go/bin/goose /usr/local/bin/goose
COPY migrations ./migrations

EXPOSE 8080

# Сначала миграции, потом запуск сервиса
CMD goose -dir ./migrations postgres "$DATABASE_URL" up && ./qa-service
