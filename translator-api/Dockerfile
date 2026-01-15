FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install git for dependencies
RUN apk add --no-cache git

# Copy go mod files (go.sum may not exist, that's OK)
COPY go.mod ./

# Download dependencies first
RUN go mod download

# Copy source code (needed for go mod tidy to see all imports)
COPY . .

# Generate/update go.sum based on actual imports
# This will analyze all source files and ensure go.sum has all required entries
RUN go mod tidy

# Verify dependencies are correct
RUN go mod verify

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o translator-api ./cmd/main.go

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates curl

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/translator-api .

# Copy templates and static files
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=10s --timeout=5s --start-period=10s --retries=3 \
    CMD curl -f http://localhost:8080/api/health || exit 1

# Run the application
CMD ["./translator-api"]

