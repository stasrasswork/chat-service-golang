# Build stage
FROM golang:alpine AS builder

# Install build dependencies
RUN apk update && apk add --no-cache git make protobuf protobuf-dev

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Generate protobuf files (if not already generated)
# RUN protoc --go_out=. --go_opt=paths=source_relative \
#     --go-grpc_out=. --go-grpc_opt=paths=source_relative \
#     --grpc-gateway_out=. --grpc-gateway_opt=paths=source_relative \
#     api/chat.proto

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /app/bin/server ./cmd/server/main.go

# Runtime stage
FROM alpine:latest

# Install ca-certificates for HTTPS and netcat for healthcheck
RUN apk update && apk --no-cache add ca-certificates tzdata netcat-openbsd

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/bin/server .

# Expose ports
EXPOSE 8080 50051

# Run the server
CMD ["./server"]

