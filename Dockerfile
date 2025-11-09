FROM golang:1.21-alpine AS builder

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

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/proofs .

# Expose default port
EXPOSE 8080

# Run the server
CMD ["./proofs", "--server", "--port", "8080"]
