# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o ssh-portfolio .

# Final stage
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/ssh-portfolio .
# Copy SSH host key if you have a persistent one, or let the app generate one on startup
# COPY .ssh/term_info_ed25519 .ssh/term_info_ed25519

EXPOSE 23234

CMD ["./ssh-portfolio"]
