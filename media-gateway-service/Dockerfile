
FROM golang:1.26 as builder

WORKDIR /app

ARG DATABASE_URL
ARG STORAGE_PATH
ARG SERVICE_BASE_URL
ARG PORT

ENV DATABASE_URL=$DATABASE_URL
ENV STORAGE_PATH=$STORAGE_PATH
ENV SERVICE_BASE_URL=$SERVICE_BASE_URL
ENV PORT=$PORT

COPY go.mod go.sum ./
RUN go mod download

#install goose clie

RUN go install github.com/pressly/goose/v3/cmd/goose@latest

COPY . .

EXPOSE 5001

RUN go build -o media-gateway-service main.go