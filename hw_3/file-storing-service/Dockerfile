# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./

RUN for attempt in 1 2 3 4 5; do \
        go mod download && exit 0; \
        echo "Download failed, retrying ($attempt/5)..."; \
        sleep 5; \
    done; \
    exit 1

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/store ./cmd/store


# Runtime stage
FROM alpine:3.22

RUN addgroup -S app && \
    adduser -S -G app app && \
    mkdir -p /app/storage && \
    chown -R app:app /app

COPY --from=builder /out/store /usr/local/bin/store

WORKDIR /app

USER app

EXPOSE 6767

ENTRYPOINT ["store"]