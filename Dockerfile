FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git ca-certificates

# Copy go mod files and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /app/auto-message-sender ./cmd/api/main.go

FROM alpine:latest

WORKDIR /root/

# Add CA certificates for HTTPS
RUN apk --no-cache add ca-certificates

# Copy binary from builder
COPY --from=builder /app/auto-message-sender .

# Copy .env
COPY --from=builder /app/.env* ./

EXPOSE 8080

CMD ["./auto-message-sender"]
