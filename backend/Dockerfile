FROM golang:1.22-bookworm AS build
WORKDIR /src
RUN apt-get update && apt-get install -y --no-install-recommends gcc libc6-dev && rm -rf /var/lib/apt/lists/*
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -tags "sqlite_math_functions" -trimpath -ldflags="-s -w" -o /out/api ./cmd/api
RUN mkdir -p /out/data

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates wget && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=build /out/api /app/api
COPY --from=build /out/data /data
RUN useradd -r -u 10001 appuser && chown -R appuser:appuser /data /app
USER appuser
ENV PORT=3000 \
    DB_PATH=/data/soundflow.db \
    LOG_LEVEL=info \
    CORS_ORIGIN=http://localhost:5173 \
    BODY_LIMIT_KIB=16 \
    BCRYPT_COST=12 \
    RATE_BURST=10 \
    RATE_REFILL_SECONDS=2 \
    SHUTDOWN_WAIT_SECONDS=15 \
    JWT_EXPIRY_HOURS=24
EXPOSE 3000
HEALTHCHECK --interval=10s --timeout=3s --retries=3 --start-period=10s \
  CMD wget -qO- http://127.0.0.1:${PORT}/health || exit 1
ENTRYPOINT ["/app/api"]
