# ================================
# Stage 1: Build Stage
# ================================
FROM golang:1.26-alpine AS builder

WORKDIR /app

# Install build dependencies (git/certs required for fetching Go packages)
RUN apk add --no-cache git ca-certificates

# 1. Cache Go modules
COPY go.mod go.sum ./
RUN go download mod || go mod download

# 2. Copy source code
COPY . .

# 3. Build statically linked Go binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o business-logic-service main.go

# ================================
# Stage 2: Minimal Runtime Stage
# ================================
FROM alpine:latest

WORKDIR /app

# Install CA certificates for outbound TLS connections
RUN apk add --no-cache ca-certificates tzdata

# Copy compiled binary from builder stage
COPY --from=builder /app/business-logic-service .

# Copy embedded migrations directory if not using //go:embed
COPY --from=builder /app/db/migrations ./db/migrations

EXPOSE 5000

# Run binary on container start
ENTRYPOINT ["./business-logic-service"]