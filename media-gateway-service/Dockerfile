
## STAGE 1: Build the Go application
FROM golang:1.24 as builder

WORKDIR /app

#wE NEED this shit for fetching Go packages
RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go download mod || go mod download

COPY . .   

#bUIld statically linked binary for Linux
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o media-gateway-service ./main.go

## STAGE 2: Create a minimal Docker image
FROM alpine:latest

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

RUN mkdir -p /app/local_storage

COPY --from=builder /app/media-gateway-service .
