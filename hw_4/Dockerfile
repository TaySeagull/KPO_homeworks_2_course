FROM golang:1.26-alpine AS builder
WORKDIR /src
RUN apk add --no-cache git
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
ARG SERVICE
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/app ./cmd/${SERVICE}
FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=builder /out/app /app
ENTRYPOINT ["/app"]
