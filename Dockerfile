FROM golang:1.24-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /out/gorag .

FROM alpine:3.22

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S app && \
    adduser -S -G app app && \
    mkdir -p /app/data/docs /app/data/metadata

COPY --from=builder /out/gorag /app/gorag
COPY --from=builder /src/web /app/web

RUN chown -R app:app /app

USER app

ENV GIN_MODE=release \
    APP_HTTP_PORT=8080 \
    DATA_DIR=/app/data \
    DATA_DOCS_DIR=/app/data/docs \
    DATA_METADATA_PATH=/app/data/metadata/documents.json

EXPOSE 8080
VOLUME ["/app/data"]

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1

CMD ["/app/gorag"]
