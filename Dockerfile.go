# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o matcher .

# Final stage
FROM alpine:3.19

WORKDIR /app

# Install runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

# Copy binary from builder
COPY --from=builder /app/matcher .
COPY --from=builder /app/data ./data
COPY --from=builder /app/db ./db
COPY --from=builder /app/docs ./docs

# Create data directory
RUN mkdir -p /app/data

# Expose default port
EXPOSE 8080

# Set environment
ENV GIN_MODE=release

# Run the binary
ENTRYPOINT ["./matcher"]
CMD ["--help"]