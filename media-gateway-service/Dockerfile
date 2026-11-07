
FROM golang/1.20-alpine as builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

#install goose clie

RUN go install github.com/pressly/goose/v3/cmd/goose@latest

COPY . .

EXPOSE 5001

RUN go build -o media-gateway-service ./cmd/main.go