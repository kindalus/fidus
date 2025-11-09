FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o proofs .

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests (needed for BAI validator)
RUN apk --no-cache add ca-certificates

# Create non-root user and group
RUN addgroup -S proofs && adduser -S -G proofs proofs

WORKDIR /home/proofs

# Copy the binary from builder and set ownership
COPY --from=builder /app/proofs ./proofs
RUN chown proofs:proofs ./proofs

# Switch to non-root user
USER proofs

# Expose default port
EXPOSE 8080

# Run the server
CMD ["./proofs", "--server", "--port", "8080"]
