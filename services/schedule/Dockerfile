FROM golang:latest AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY libs/. ./libs
COPY proto/. ./proto
COPY services/schedule/. ./services/schedule

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o schedule \
    ./services/schedule/cmd/schedule/main.go

RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o migrate \
    ./services/schedule/cmd/migrate/main.go

FROM alpine:3.21 AS schedule

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/schedule .
COPY --from=builder /app/migrate .
COPY --from=builder /app/services/schedule/migrations/. ./migrations/.

EXPOSE 50051