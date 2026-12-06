FROM golang:1.26-alpine AS builder

WORKDIR /src

COPY go.mod ./
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/gateway ./cmd/gateway

FROM alpine:3.22

RUN addgroup -S app && adduser -S -G app app

COPY --from=builder /out/gateway /usr/local/bin/gateway

WORKDIR /app

USER app

EXPOSE 6769

ENTRYPOINT ["gateway"]
