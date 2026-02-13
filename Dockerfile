# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build as a static binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o ssh-portfolio .

# Final stage
FROM alpine:latest

WORKDIR /app

# Install ca-certificates in case the app drives external https requests
RUN apk --no-cache add ca-certificates

COPY --from=builder /app/ssh-portfolio .

# Create a directory for keys to be persisted
RUN mkdir /app/.ssh && chmod 700 /app/.ssh

# Expose the port defined in main.go
EXPOSE 8301

# Run the binary
CMD ["./ssh-portfolio"]
