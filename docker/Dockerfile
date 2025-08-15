# Build stage
FROM golang:1.24-alpine AS builder

# Set the working directory in the container
WORKDIR /app

# Install necessary build tools
RUN apk add --no-cache git make

# Copy go.mod and go.sum first to leverage Docker cache
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the application with optimizations
# The build command targets the main.go file in the cmd/server directory
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o backend ./cmd/server/main.go

# Final stage
FROM alpine:3.19

# Set the working directory
WORKDIR /app

# Add necessary runtime dependencies
RUN apk add --no-cache ca-certificates tzdata

# Copy the binary from the builder stage
COPY --from=builder /app/backend /app/backend

# Copy any necessary config files or static assets
COPY --from=builder /app/migrations /app/migrations

# Create a non-root user and switch to it
RUN adduser -D -u 1000 appuser
USER appuser

# Expose the port the app runs on
EXPOSE 8080

# Command to run the application
CMD ["/app/backend"]
