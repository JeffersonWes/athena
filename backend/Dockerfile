# syntax=docker/dockerfile:1

# Build stage
FROM golang:1.23-alpine AS builder
WORKDIR /app

# Install build deps
RUN apk add --no-cache git ca-certificates && update-ca-certificates

# Pre-cache modules
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build statically linked binary
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server

# Runtime stage
FROM alpine:3.20
RUN apk --no-cache add ca-certificates && update-ca-certificates
WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/server ./server

EXPOSE 8080

# Environment variables (can be overridden by compose)
ENV DATABASE_URL="" \
    NATS_URL=""

CMD ["/root/server"]
