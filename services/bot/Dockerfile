FROM golang:latest AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY libs/. ./libs
COPY proto/. ./proto
COPY services/bot/. ./services/bot

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o bot \
    ./services/bot/cmd/main.go

FROM alpine:3.21 AS bot

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/bot .