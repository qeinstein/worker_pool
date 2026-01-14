# Build the static binary
FROM golang:1.22.5-alpine AS builder

# Install git/ca-certificates if needed for external dependencies
RUN apk add --no-cache git ca-certificates

WORKDIR /app

# Leverage Docker cache for dependencies
COPY go.mod ./
# If you have a go.sum, uncomment the next line:
# COPY go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
# CGO_ENABLED=0 creates a statically linked binary
# GOOS=linux ensures it runs in the container even if built on Mac/Windows
RUN CGO_ENABLED=0 GOOS=linux go build -o /worker_pool_bin ./cmd/workerpool/main.go

# STEP 2: Create final lightweight image
FROM alpine:latest
RUN apk add --no-cache ca-certificates

WORKDIR /root/

# Copy only the compiled binary from the builder stage
COPY --from=builder /worker_pool_bin .

# Run the application
ENTRYPOINT ["./worker_pool_bin"]