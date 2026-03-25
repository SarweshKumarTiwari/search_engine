# Build stage
FROM golang:1.25.0-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application with optimizations for small size
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o crawler ./cmd/crawler/main.go

# Final stage
FROM alpine:3.18

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/crawler .

# Expose port
EXPOSE 8080

# Run the application
CMD ["./crawler"]
