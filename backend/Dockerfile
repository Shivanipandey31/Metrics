# ---------- Build Stage ----------
FROM golang:1.26.1 AS builder

WORKDIR /app

# Copy go files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build Go binary
RUN go build -o main .

# ---------- Final Stage ----------
FROM debian:bookworm-slim

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/main .

# Expose backend port
EXPOSE 8080

# Run app
CMD ["./main"]