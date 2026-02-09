# Build Stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -o cloudflare-turn-exporter ./cmd/cloudflare-turn-exporter

# Final Stage
FROM alpine:3.23.3

WORKDIR /app

# Install ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates

# Copy binary from builder
COPY --from=builder /app/cloudflare-turn-exporter .
COPY --from=builder /app/configs ./configs

# Expose port
EXPOSE 9091

# Run
CMD ["./cloudflare-turn-exporter"]
