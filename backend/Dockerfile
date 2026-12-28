# syntax=docker/dockerfile:1.7

# ---- Build Stage ----
FROM golang:1.26.1-alpine AS builder

WORKDIR /src

RUN apk add --no-cache ca-certificates tzdata

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download && go mod verify

COPY cmd ./cmd
COPY internal ./internal

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/cinema-hub-api ./cmd/server

# ---- Runtime Stage ----
FROM alpine:3.25 AS runtime

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S -g 10001 appgroup \
    && adduser -S -u 10001 -G appgroup -h /app -s /sbin/nologin appuser

WORKDIR /app

COPY --from=builder /out/cinema-hub-api /app/cinema-hub-api
COPY migrations /app/migrations

RUN chown -R appuser:appgroup /app

USER appuser:appgroup

ENV TZ=Asia/Ho_Chi_Minh \
    SERVER_PORT=8080 \
    MIGRATIONS_DIR=/app/migrations

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
    CMD wget -qO- "http://127.0.0.1:${SERVER_PORT:-8080}/api/v1/actuator/health" > /dev/null || exit 1

ENTRYPOINT ["/app/cinema-hub-api"]
