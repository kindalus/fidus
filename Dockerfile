FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o fidus .

# Final stage
FROM alpine:latest

# Install runtime dependencies:
# - ca-certificates: for HTTPS requests (needed for BAI validator)
# - poppler-utils: for pdftotext (needed for SBA validator fallback)
# - tzdata: for timezone support
RUN apk --no-cache add ca-certificates poppler-utils tzdata

# Set timezone to Africa/Luanda
ENV TZ=Africa/Luanda
RUN ln -sf /usr/share/zoneinfo/Africa/Luanda /etc/localtime && \
    echo "Africa/Luanda" > /etc/timezone

# Create non-root user and group
RUN addgroup -S fidus && adduser -S -G fidus fidus

WORKDIR /home/fidus

# Copy the binary from builder and set ownership
COPY --from=builder /app/fidus ./fidus
RUN chown fidus:fidus ./fidus

# Switch to non-root user
USER fidus

# Expose default port
EXPOSE 8080

# Run the server
CMD ["./fidus", "--server", "--port", "8080"]
