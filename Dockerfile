# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o playstore-service cmd/server/main.go

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binary từ builder
COPY --from=builder /app/playstore-service .

# Copy config mẫu
COPY --from=builder /app/config.example.yaml ./config.example.yaml

# Expose port
EXPOSE 8080

# Run
CMD ["./playstore-service"]
