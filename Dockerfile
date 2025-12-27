# syntax=docker/dockerfile:1

# Build Stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy module files first for caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code
COPY . .

# Build the application
# CGO_ENABLED=0 since we are using pure Go sqlite
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o monolog ./cmd/server/main.go

# Final Stage
FROM alpine:latest

WORKDIR /app

# Install ca-certificates for HTTPS
RUN apk add --no-cache ca-certificates

# Copy the binary and static assets
COPY --from=builder /app/monolog .
COPY --from=builder /app/static ./static

# Expose the port (Dokku will override PORT env var)
EXPOSE 8080

# Run the application
CMD ["./monolog"]
