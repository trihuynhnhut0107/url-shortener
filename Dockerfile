# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Enable CGO_ENABLED=0 for a static binary
ENV CGO_ENABLED=0 GOOS=linux

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build the application
RUN go build -o bin/api ./cmd/api/main.go

# Run stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from the builder stage
COPY --from=builder /app/bin/api ./bin/api

EXPOSE 8080

CMD ["./bin/api"]
